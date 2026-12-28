package visvise

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/tencentyun/cos-go-sdk-v5"
)

// FileInput represents the input file type
type FileInput interface{}

// StringFileInput is a string file path or COS URL
type StringFileInput string

// BytesFileInput is raw bytes content
type BytesFileInput []byte

// isCosURL checks if a string is a VISVISE platform COS URL
func isCosURL(s string) bool {
	return strings.HasPrefix(s, "https://") && strings.Contains(s, ".myqcloud.com") && strings.Contains(s, ".cos.")
}

// isLocalFile checks if a string is an existing local file path
func isLocalFile(s string) bool {
	info, err := os.Stat(s)
	return err == nil && !info.IsDir()
}

// sniffExtension detects file type from binary content using magic bytes
func sniffExtension(data []byte, defaultExt string) string {
	if len(data) == 0 {
		if !strings.HasPrefix(defaultExt, ".") {
			defaultExt = "." + defaultExt
		}
		return defaultExt
	}

	// PNG image
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}) {
		return ".png"
	}
	// JPEG image
	if len(data) >= 3 && bytes.Equal(data[:3], []byte{0xFF, 0xD8, 0xFF}) {
		return ".jpg"
	}
	// GIF image
	if len(data) >= 6 && (bytes.Equal(data[:6], []byte("GIF87a")) || bytes.Equal(data[:6], []byte("GIF89a"))) {
		return ".gif"
	}
	// BMP image
	if len(data) >= 2 && bytes.Equal(data[:2], []byte("BM")) {
		return ".bmp"
	}
	// WebP image
	if len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")) {
		return ".webp"
	}
	// TIFF image
	if len(data) >= 4 && (bytes.Equal(data[:4], []byte{0x49, 0x49, 0x2A, 0x00}) || bytes.Equal(data[:4], []byte{0x4D, 0x4D, 0x00, 0x2A})) {
		return ".tiff"
	}

	// FBX binary (Kaydara FBX Binary first 16 chars: "Kaydara FBX Bina")
	if len(data) >= 16 && string(data[:16]) == "Kaydara FBX Bina" {
		return ".fbx"
	}
	// GLB (binary glTF)
	if len(data) >= 4 && bytes.Equal(data[:4], []byte("glTF")) {
		return ".glb"
	}
	// FBX ASCII (starts with comment or FBXHeaderExtension)
	if len(data) >= 1 && data[0] == ';' && bytes.Contains(data[:200], []byte("FBX")) {
		return ".fbx"
	}
	if len(data) >= 18 && string(data[:18]) == "FBXHeaderExtension" {
		return ".fbx"
	}
	// OBJ text format
	head := bytes.TrimLeft(data[:64], " \t\r\n")
	if bytes.HasPrefix(head, []byte("v ")) ||
		bytes.HasPrefix(head, []byte("vn ")) ||
		bytes.HasPrefix(head, []byte("vt ")) ||
		bytes.HasPrefix(head, []byte("f ")) ||
		bytes.HasPrefix(head, []byte("o ")) ||
		bytes.HasPrefix(head, []byte("g ")) ||
		bytes.HasPrefix(head, []byte("mtllib ")) {
		return ".obj"
	}

	// MP4/MOV video (ftyp box at offset 4)
	if len(data) >= 12 && bytes.Equal(data[4:8], []byte("ftyp")) {
		brand := data[8:12]
		if bytes.Equal(brand, []byte("qt  ")) || bytes.Equal(brand, []byte("moov")) {
			return ".mov"
		}
		return ".mp4"
	}
	// WebM video
	if len(data) >= 4 && bytes.Equal(data[:4], []byte{0x1A, 0x45, 0xDF, 0xA3}) {
		return ".webm"
	}
	// AVI video
	if len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("AVI ")) {
		return ".avi"
	}

	// ZIP archive
	if isZip(data) {
		return ".zip"
	}

	// glTF JSON text
	stripped := bytes.TrimLeft(data[:128], " \t\r\n")
	if bytes.HasPrefix(stripped, []byte("{")) && bytes.Contains(data[:256], []byte(`"asset"`)) && bytes.Contains(data[:512], []byte(`"version"`)) {
		return ".gltf"
	}
	// OBJ comment line
	if bytes.HasPrefix(stripped, []byte("#")) && (bytes.Contains(data[:512], []byte("\nv ")) || bytes.Contains(data[:512], []byte("\no "))) {
		return ".obj"
	}

	// Fallback to default
	if !strings.HasPrefix(defaultExt, ".") {
		defaultExt = "." + defaultExt
	}
	return defaultExt
}

// genRandomFilename generates a unique filename with given extension
func genRandomFilename(suffix string) string {
	if !strings.HasPrefix(suffix, ".") {
		suffix = "." + suffix
	}
	return uuid.New().String() + suffix
}

// Client is the main entry point for the VISVISE Weaver SDK
type Client struct {
	http *HTTPClient
	api  *VisviseAPI
}

// NewClient creates a new VISVISE client.
//
// 必需参数:
//   - appID: 应用 ID
//   - secretKey: 密钥
//
// 可选参数 (*ClientOptions):
//   - Env: 运行环境，默认 EnvProd (生产环境)
//   - Timeout: HTTP 超时时间（秒），默认 30
//   - Debug: 是否开启调试日志，默认 false
//
// 示例:
//
//	// 使用默认配置（生产环境，30秒超时）
//	client := visvise.NewClient("app_id", "secret_key", nil)
//
//	// 自定义环境
//	client := visvise.NewClient("app_id", "secret_key",
//	  visvise.NewClientOptions().SetEnv(visvise.EnvDev))
//
//	// 开启调试日志
//	client := visvise.NewClient("app_id", "secret_key",
//	  visvise.NewClientOptions().SetDebug(true))
//
//	// 自定义超时
//	client := visvise.NewClient("app_id", "secret_key",
//	  visvise.NewClientOptions().SetTimeout(60).SetDebug(true))
func NewClient(appID, secretKey string, opts *ClientOptions) *Client {
	if opts == nil {
		opts = NewClientOptions()
	}

	httpClient := NewHTTPClient(appID, secretKey, opts.Env, opts.Timeout)
	httpClient.Debug = opts.Debug
	if opts.Debug {
		SetDebug(true)
	}
	api := NewVisviseAPI(httpClient)

	return &Client{
		http: httpClient,
		api:  api,
	}
}

// NewClientDefault creates a new VISVISE client with default settings.
// Defaults: EnvProd, Timeout=30, Debug=false.
//
// Deprecated: Use NewClient with optional parameters instead.
//
// 示例:
//
//	client := visvise.NewClientDefault("app_id", "secret_key")
func NewClientDefault(appID, secretKey string) *Client {
	return NewClient(appID, secretKey, nil)
}

// GetAPI returns the underlying API instance
func (c *Client) GetAPI() *VisviseAPI {
	return c.api
}

// SetDebug enables or disables debug logging for all HTTP requests.
// When enabled, logs request path, request body, response status, and response body.
func (c *Client) SetDebug(enabled bool) *Client {
	c.http.Debug = enabled
	c.api.http.Debug = enabled
	if enabled {
		SetDebug(true) // Also enable global logger's debug level
	}
	return c
}

// resolveFile resolves a file input to a COS URL
func (c *Client) resolveFile(source FileInput, isTemp bool, rtx string) (string, error) {
	// If source is a string
	if s, ok := source.(string); ok {
		// Check if it's a local file path
		if isLocalFile(s) {
			return c.uploadFile(s, filepath.Base(s), isTemp, rtx)
		}
		// Not a local file, check if it's a COS URL
		if isCosURL(s) {
			return s, nil
		}
		// Not a local file and not a COS URL
		return "", fmt.Errorf("local file not found: %s. If passing a COS URL, it must be a VISVISE platform COS URL (format: https://{bucket}.cos.{region}.myqcloud.com/...)", s)
	}

	// If source is bytes
	if b, ok := source.([]byte); ok {
		filename := genRandomFilename(sniffExtension(b, ".bin"))
		return c.uploadBytes(b, filename, isTemp, rtx)
	}

	// If source is io.Reader
	if r, ok := source.(io.Reader); ok {
		data, err := io.ReadAll(r)
		if err != nil {
			return "", fmt.Errorf("failed to read data: %w", err)
		}
		filename := genRandomFilename(sniffExtension(data, ".bin"))
		return c.uploadBytes(data, filename, isTemp, rtx)
	}

	return "", fmt.Errorf("unsupported file input type")
}

// resolveDecompositionPlan resolves the decomposition plan (a json file) to a COS URL.
// Local paths keep their original filename; bytes / io.Reader have no magic number to
// sniff as json, so they fall back to the ".json" extension.
// Returns "" when not set, in which case the field is omitted from the request.
func (c *Client) resolveDecompositionPlan(plan FileInput, rtx string) (string, error) {
	if plan == nil {
		return "", nil
	}
	if s, ok := plan.(string); ok {
		if s == "" {
			return "", nil
		}
		return c.resolveFile(s, false, rtx)
	}

	var data []byte
	switch v := plan.(type) {
	case []byte:
		data = v
	case io.Reader:
		b, err := io.ReadAll(v)
		if err != nil {
			return "", fmt.Errorf("failed to read decomposition plan: %w", err)
		}
		data = b
	default:
		return "", errors.New("unsupported file input type for decomposition plan")
	}
	return c.uploadBytes(data, genRandomFilename(sniffExtension(data, ".json")), false, rtx)
}

func (c *Client) uploadFile(path string, filename string, isTemp bool, rtx string) (string, error) {
	cred, err := c.api.GetCosCred(isTemp, false, rtx)
	if err != nil {
		return "", err
	}

	// Read file content
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	if filename == "" {
		filename = filepath.Base(path)
	}
	return c.uploadWithCred(cred, data, filename)
}

func (c *Client) uploadBytes(data []byte, filename string, isTemp bool, rtx string) (string, error) {
	cred, err := c.api.GetCosCred(isTemp, false, rtx)
	if err != nil {
		return "", err
	}

	return c.uploadWithCred(cred, data, filename)
}

func (c *Client) uploadWithCred(cred *GetCosCredResult, data []byte, filename string) (string, error) {
	if filename == "" {
		filename = "upload.bin"
	}
	ext := filepath.Ext(filename)
	filename = strings.TrimSuffix(filename, ext) + "_" + strings.ReplaceAll(uuid.New().String(), "-", "")[:24] + ext

	cosKey := strings.TrimRight(cred.PathPrefix, "/") + "/" + filename

	// Initialize COS client with session token transport
	bucketURL, _ := url.Parse(fmt.Sprintf("https://%s.cos.%s.myqcloud.com", cred.Bucket, cred.Region))
	baseURL := &cos.BaseURL{BucketURL: bucketURL}

	httpClient := &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:     cred.Cred.TmpSecretID,
			SecretKey:    cred.Cred.TmpSecretKey,
			SessionToken: cred.Cred.SessionToken,
		},
	}

	client := cos.NewClient(baseURL, httpClient)

	_, err := client.Object.Put(context.Background(), cosKey, bytes.NewReader(data), nil)
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	cosURL := fmt.Sprintf("https://%s.cos.%s.myqcloud.com/%s", cred.Bucket, cred.Region, cosKey)
	return cosURL, nil
}

// resolveModelFile resolves a model file to a COS URL, handling zip packaging automatically
func (c *Client) resolveModelFile(source FileInput, isTemp bool, rtx string) (string, error) {
	// If source is a string
	if s, ok := source.(string); ok {
		// Check if it's a local file path
		if isLocalFile(s) {
			ext := strings.ToLower(filepath.Ext(s))
			modelExtensions := map[string]bool{".fbx": true, ".obj": true, ".glb": true, ".gltf": true}

			if modelExtensions[ext] {
				// Model file needs to be zipped
				data, err := os.ReadFile(s)
				if err != nil {
					return "", fmt.Errorf("failed to read file: %w", err)
				}
				srcFilename := filepath.Base(s)
				stem := strings.TrimSuffix(srcFilename, filepath.Ext(srcFilename))
				zipFilename := stem + ".zip"
				return c.uploadZip(data, srcFilename, zipFilename, isTemp, rtx)
			}
			// .zip or other format, upload directly
			return c.uploadFile(s, filepath.Base(s), isTemp, rtx)
		}
		// Not a local file, check if it's a COS URL
		if isCosURL(s) {
			return s, nil
		}
		// Not a local file and not a COS URL
		return "", fmt.Errorf("local file not found: %s. If passing a COS URL, it must be a VISVISE platform COS URL (format: https://{bucket}.cos.{region}.myqcloud.com/...)", s)
	}

	var data []byte

	switch v := source.(type) {
	case []byte:
		data = v

	case io.Reader:
		var err error
		data, err = io.ReadAll(v)
		if err != nil {
			return "", fmt.Errorf("failed to read data: %w", err)
		}
	}

	// Check if data is already a zip
	if isZip(data) {
		filename := genRandomFilename(".zip")
		return c.uploadBytes(data, filename, isTemp, rtx)
	}

	// Not a zip: detect extension (fbx/obj/glb etc), default to .fbx and package
	filename := genRandomFilename(sniffExtension(data, ".fbx"))
	stem := strings.TrimSuffix(filename, filepath.Ext(filename))
	zipFilename := stem + ".zip"
	return c.uploadZip(data, filename, zipFilename, isTemp, rtx)
}

func isZip(data []byte) bool {
	return len(data) >= 4 && data[0] == 0x50 && data[1] == 0x4B && data[2] == 0x03 && data[3] == 0x04
}

func (c *Client) uploadZip(data []byte, innerFilename, zipFilename string, isTemp bool, rtx string) (string, error) {
	// Create zip in memory
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)

	_, err := zw.Create(innerFilename)
	if err != nil {
		return "", fmt.Errorf("failed to create zip entry: %w", err)
	}

	w, err := zw.Create(innerFilename)
	if err != nil {
		return "", fmt.Errorf("failed to create zip entry: %w", err)
	}
	_, err = w.Write(data)
	if err != nil {
		return "", fmt.Errorf("failed to write to zip: %w", err)
	}

	if err := zw.Close(); err != nil {
		return "", fmt.Errorf("failed to close zip: %w", err)
	}

	return c.uploadBytes(buf.Bytes(), zipFilename, isTemp, rtx)
}

// buildModelZip builds a model zip with JSON parameters
func (c *Client) buildModelZip(source FileInput, jsonData map[string]interface{}, filename string) ([]byte, string, error) {
	var data []byte
	var srcFilename string

	switch v := source.(type) {
	case string:
		if !isLocalFile(v) {
			return nil, "", fmt.Errorf("model_path only accepts local file path or binary content, not COS URL: %s", v)
		}
		var err error
		data, err = os.ReadFile(v)
		if err != nil {
			return nil, "", fmt.Errorf("failed to read file: %w", err)
		}
		srcFilename = filename
		if srcFilename == "" {
			srcFilename = filepath.Base(v)
		}

	case []byte:
		data = v
		srcFilename = filename
		if srcFilename == "" {
			// Auto-detect extension for bytes input
			srcFilename = genRandomFilename(sniffExtension(data, ".fbx"))
		}

	default:
		var err error
		data, err = io.ReadAll(v.(io.Reader))
		if err != nil {
			return nil, "", fmt.Errorf("failed to read data: %w", err)
		}
		srcFilename = filename
		if srcFilename == "" {
			if name, ok := v.(interface{ Name() string }); ok {
				srcFilename = filepath.Base(name.Name())
			}
		}
		if srcFilename == "" {
			// Auto-detect extension for reader input
			srcFilename = genRandomFilename(sniffExtension(data, ".fbx"))
		}
	}

	jsonBytes, err := json.Marshal(jsonData)
	if err != nil {
		return nil, "", fmt.Errorf("failed to marshal JSON: %w", err)
	}

	var newFiles map[string][]byte

	// If data is already a zip, extract and repack
	if isZip(data) {
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, "", fmt.Errorf("failed to read zip: %w", err)
		}

		existing := make(map[string][]byte)
		for _, f := range zr.File {
			rc, err := f.Open()
			if err != nil {
				return nil, "", fmt.Errorf("failed to open zip entry: %w", err)
			}
			content, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return nil, "", fmt.Errorf("failed to read zip entry: %w", err)
			}
			existing[f.Name] = content
		}

		// Find model file (first non-.json entry)
		var modelEntry string
		for name := range existing {
			if !strings.HasSuffix(strings.ToLower(name), ".json") {
				modelEntry = name
				break
			}
		}

		if modelEntry == "" {
			return nil, "", errors.New("no model file found in zip (non-.json entry)")
		}

		stem := strings.TrimSuffix(modelEntry, filepath.Ext(modelEntry))
		jsonEntry := stem + ".json"

		newFiles = make(map[string][]byte)
		for k, v := range existing {
			if k != jsonEntry {
				newFiles[k] = v
			}
		}
		newFiles[jsonEntry] = jsonBytes

	} else {
		// Single model file, package directly
		stem := strings.TrimSuffix(srcFilename, filepath.Ext(srcFilename))
		jsonEntry := stem + ".json"

		newFiles = map[string][]byte{
			srcFilename: data,
			jsonEntry:   jsonBytes,
		}
	}

	// Build zip
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)
	for name, content := range newFiles {
		w, err := zw.Create(name)
		if err != nil {
			return nil, "", fmt.Errorf("failed to create zip entry: %w", err)
		}
		_, err = w.Write(content)
		if err != nil {
			return nil, "", fmt.Errorf("failed to write to zip: %w", err)
		}
	}
	if err := zw.Close(); err != nil {
		return nil, "", fmt.Errorf("failed to close zip: %w", err)
	}

	// Determine zip filename
	var zipFilename string
	if len(newFiles) == 2 {
		for name := range newFiles {
			if strings.HasSuffix(strings.ToLower(name), ".zip") {
				zipFilename = name
				break
			}
		}
	}
	if zipFilename == "" {
		zipFilename = "model.zip"
	}

	return buf.Bytes(), zipFilename, nil
}

// resolveAlgorithmModel resolves the algorithm model name
func (c *Client) resolveAlgorithmModel(algorithmModel string, nodeType NodeType, subType *int, rtx string) (string, error) {
	if algorithmModel != "" {
		return algorithmModel, nil
	}

	models, err := c.api.ListAlgorithmModel(int(nodeType), subType, rtx)
	if err != nil {
		return "", err
	}

	if len(models) == 0 {
		return "", fmt.Errorf("no available algorithm model for node_type=%d. Please apply through the platform or specify algorithm_model manually", nodeType)
	}

	log.Printf("algorithm_model not specified, auto-selecting first available model: %s", models[0])
	return models[0], nil
}

// WaitModel polls and waits for model generation to complete
func (c *Client) WaitModel(modelID string, rtx string, opts *WaitOptions) (*ModelInfo, error) {
	if opts == nil {
		opts = DefaultWaitOptions()
	}

	start := time.Now()
	interval := opts.GetInterval()

	for {
		elapsed := time.Since(start)
		if elapsed >= time.Duration(opts.Timeout)*time.Second {
			return nil, NewPollingTimeoutError(modelID, opts.Timeout)
		}

		models, _, err := c.api.GetModelList([]string{modelID}, nil, nil, "", 10, 1, 0, nil, nil, rtx)
		if err != nil {
			// Network errors: log and continue retry
			if _, ok := err.(*NetworkError); ok {
				log.Printf("API error during polling (will retry): %v", err)
				time.Sleep(interval)
				continue
			}
			// Other errors: return immediately
			return nil, err
		}

		if len(models) == 0 {
			log.Printf("Model %s not found, continuing to wait...", modelID)
			time.Sleep(interval)
			continue
		}

		model := models[0]

		if model.Status == int(ModelStatusSuccess) {
			log.Printf("Model %s generated successfully (time: %ds) output_model=%s",
				modelID, model.TimeCost, model.OutputModel)
			return &model, nil
		}

		if model.Status == int(ModelStatusFailed) {
			reason := ""
			code := -1
			if model.FailedReason != nil {
				reason = model.FailedReason.Reason
				code = model.FailedReason.Code
			}
			return nil, NewModelGenerationError(
				fmt.Sprintf("Model generation failed: %s", reason),
				code,
				modelID,
				"",
			)
		}

		// PENDING or RUNNING
		statusName := "pending"
		if model.Status == int(ModelStatusRunning) {
			statusName = "generating"
		}
		log.Printf("Model %s %s, remaining time: %ds (waited: %.0fs)",
			modelID, statusName, model.RemainingTime, elapsed.Seconds())
		time.Sleep(interval)
	}
}

// ════════════════════════════════════════════════════════════════════
// High-level methods: gen_xxx (simplified with Options)
// ════════════════════════════════════════════════════════════════════

// GenStyleTransfer runs a style transfer workflow and synchronously saves its result as an asset.
func (c *Client) GenStyleTransfer(inputView FileInput, rtx string, opts *GenStyleTransferOptions) (string, error) {
	if opts == nil {
		opts = NewGenStyleTransferOptions()
	}

	inputURL, err := c.resolveFile(inputView, false, rtx)
	if err != nil {
		return "", err
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypePreprocess2D, nil, rtx)
	if err != nil {
		return "", err
	}

	resultImage, err := c.api.StyleTransfer(inputURL, opts.StyleType, rtx)
	if err != nil {
		return "", err
	}
	if resultImage == "" {
		return "", fmt.Errorf("style_transfer returned an empty result_image")
	}

	return c.api.GenPreprocess(
		opts.Name, inputURL, PreprocessTypeStylized, resolvedModel,
		&StyleParam{StyleType: opts.StyleType, ResultImage: resultImage}, nil, rtx,
	)
}

// GenPatterAutoRemove runs a pattern auto-removal workflow and synchronously saves its result as an asset.
func (c *Client) GenPatterAutoRemove(inputView FileInput, rtx string, opts *GenPatterAutoRemoveOptions) (string, error) {
	if opts == nil {
		opts = NewGenPatterAutoRemoveOptions()
	}

	inputURL, err := c.resolveFile(inputView, false, rtx)
	if err != nil {
		return "", err
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypePreprocess2D, nil, rtx)
	if err != nil {
		return "", err
	}

	resultImage, err := c.api.PatterAutoRemove(inputURL, rtx)
	if err != nil {
		return "", err
	}
	if resultImage == "" {
		return "", fmt.Errorf("patter_auto_remove returned an empty result_image")
	}

	return c.api.GenPreprocess(
		opts.Name, inputURL, PreprocessTypePatterned, resolvedModel,
		nil, &RemovePatternParam{ResultImage: resultImage}, rtx,
	)
}

// Gen360 generates multi-view images from an image
// Simplified version using Gen360Options
func (c *Client) Gen360(mainView FileInput, rtx string, opts *Gen360Options) (string, error) {
	if opts == nil {
		opts = NewGen360Options()
	}

	// Upload views
	mainURL, err := c.resolveFile(mainView, false, rtx)
	if err != nil {
		return "", err
	}

	view := &View{MainView: mainURL}

	if opts.BackView != nil {
		backURL, err := c.resolveFile(opts.BackView, false, rtx)
		if err != nil {
			return "", err
		}
		view.BackView = backURL
	}

	if opts.LeftView != nil {
		leftURL, err := c.resolveFile(opts.LeftView, false, rtx)
		if err != nil {
			return "", err
		}
		view.LeftView = leftURL
	}

	if opts.RightView != nil {
		rightURL, err := c.resolveFile(opts.RightView, false, rtx)
		if err != nil {
			return "", err
		}
		view.RightView = rightURL
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeImgTo360, nil, rtx)
	if err != nil {
		return "", err
	}

	img360 := map[string]interface{}{
		"algorithm_model": resolvedModel,
	}
	if opts.EnableAPose != nil {
		img360["enable_a_pose"] = *opts.EnableAPose
	}
	if opts.Prompt != "" {
		img360["prompt"] = opts.Prompt
	}
	if opts.Style != "" {
		img360["style"] = opts.Style
	}
	if opts.EnableHeadRefinement != nil {
		img360["enable_head_refinement"] = *opts.EnableHeadRefinement
	}
	if opts.AspectRatio != "" {
		img360["aspect_ratio"] = opts.AspectRatio
	}
	if opts.EnableBackgroundRemoval != nil {
		img360["enable_background_removal"] = *opts.EnableBackgroundRemoval
	}
	if opts.Seed != nil {
		img360["seed"] = *opts.Seed
	}
	if opts.Enable15Deg != nil {
		img360["enable_15deg"] = *opts.Enable15Deg
	}
	if opts.EnableBoxGuidedMatte != nil {
		img360["enable_box_guided_matte"] = *opts.EnableBoxGuidedMatte
	}
	if len(opts.ExtraReferences) > 0 {
		extraRefs, err := c.resolveExtraReferences(opts.ExtraReferences, rtx)
		if err != nil {
			return "", err
		}
		img360["extra_references"] = extraRefs
	}
	if opts.Revision != nil {
		revision, err := c.resolveRevision(opts.Revision, rtx)
		if err != nil {
			return "", err
		}
		img360["revision"] = revision
	}

	return c.api.GenMultiViews(opts.Name, view, map[string]interface{}{
		"image_gen_360_params": img360,
	}, rtx)
}

// resolveExtraReferences uploads the image-to-360 reference images and returns
// the parameter list ready to be sent to the server.
func (c *Client) resolveExtraReferences(
	refs []ImageGen360ExtraReference,
	rtx string,
) ([]map[string]interface{}, error) {
	result := make([]map[string]interface{}, 0, len(refs))
	for _, ref := range refs {
		path, err := c.resolveFile(ref.Path, false, rtx)
		if err != nil {
			return nil, err
		}
		item := map[string]interface{}{"path": path}
		if ref.Prompt != "" {
			item["prompt"] = ref.Prompt
		}
		result = append(result, item)
	}
	return result, nil
}

// resolveRevision uploads the views of the image-to-360 revision parameters and
// returns the parameter object ready to be sent to the server.
func (c *Client) resolveRevision(
	revision *ImageGen360Revision,
	rtx string,
) (map[string]interface{}, error) {
	result := map[string]interface{}{}
	if revision.Caption != "" {
		result["caption"] = revision.Caption
	}
	if revision.Prompt != "" {
		result["prompt"] = revision.Prompt
	}
	if revision.Views == nil {
		return result, nil
	}

	fields := []struct {
		key   string
		value FileInput
	}{
		{"main_view", revision.Views.MainView},
		{"back_view", revision.Views.BackView},
		{"left_view", revision.Views.LeftView},
		{"right_view", revision.Views.RightView},
		{"top_view", revision.Views.TopView},
		{"bottom_view", revision.Views.BottomView},
		{"front_view", revision.Views.FrontView},
		{"front_left_view", revision.Views.FrontLeftView},
		{"front_right_view", revision.Views.FrontRightView},
	}

	views := map[string]interface{}{}
	for _, f := range fields {
		if isEmptyFileInput(f.value) {
			continue
		}
		url, err := c.resolveFile(f.value, false, rtx)
		if err != nil {
			return nil, err
		}
		views[f.key] = url
	}
	if len(views) > 0 {
		result["views"] = views
	}
	return result, nil
}

// GenHighModel generates a high-detail 3D model from images
// Simplified version using GenHighModelOptions
func (c *Client) GenHighModel(mainView FileInput, rtx string, opts *GenHighModelOptions) (string, error) {
	if opts == nil {
		opts = NewGenHighModelOptions()
	}

	view := &View{}

	mainURL, err := c.resolveFile(mainView, false, rtx)
	if err != nil {
		return "", err
	}
	view.MainView = mainURL

	if opts.BackView != nil {
		backURL, err := c.resolveFile(opts.BackView, false, rtx)
		if err != nil {
			return "", err
		}
		view.BackView = backURL
	}

	if opts.LeftView != nil {
		leftURL, err := c.resolveFile(opts.LeftView, false, rtx)
		if err != nil {
			return "", err
		}
		view.LeftView = leftURL
	}

	if opts.RightView != nil {
		rightURL, err := c.resolveFile(opts.RightView, false, rtx)
		if err != nil {
			return "", err
		}
		view.RightView = rightURL
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeImgTo3DHigh, nil, rtx)
	if err != nil {
		return "", err
	}

	imgParams := map[string]interface{}{
		"algorithm_model":     resolvedModel,
		"output_model_format": opts.OutputModelFormat,
		"face_type":           opts.FaceType,
		"enable_pbr":          opts.EnablePbr,
		"strict_mode":         opts.StrictMode,
	}
	if opts.FaceNum != nil {
		imgParams["face_num"] = *opts.FaceNum
	}
	if opts.SegmentModelID != "" {
		imgParams["segment_model_id"] = opts.SegmentModelID
	}
	if opts.ComponentLabel != nil {
		imgParams["component_label"] = *opts.ComponentLabel
	}
	if opts.InputPkg != nil {
		imgParams["input_pkg"] = *opts.InputPkg
	}
	if opts.Seed != nil {
		imgParams["seed"] = *opts.Seed
	}
	if opts.Verbose != nil {
		imgParams["verbose"] = *opts.Verbose
	}
	if opts.InputModel != nil {
		imgParams["input_model"] = *opts.InputModel
	}
	if opts.Resolution != nil {
		imgParams["resolution"] = *opts.Resolution
	}
	if opts.Preparation != nil {
		imgParams["preparation"] = *opts.Preparation
	}
	if opts.PostprocessMode != nil {
		imgParams["postprocess_mode"] = *opts.PostprocessMode
	}
	if opts.SculptMethod != nil {
		imgParams["sculpt_method"] = *opts.SculptMethod
	}

	modelIDs, err := c.api.Gen3DModel(&Gen3DModelRequest{
		Name:      opts.Name,
		NodeType:  int(NodeTypeImgTo3DHigh),
		Params:    map[string]interface{}{"image_gen_model_params": imgParams},
		InputView: view,
	}, rtx)
	if err != nil {
		return "", err
	}

	if len(modelIDs) > 0 {
		return modelIDs[0], nil
	}
	return "", nil
}

// GenMidModel generates a mid-detail 3D model from images
// Simplified version using GenMidModelOptions
func (c *Client) GenMidModel(mainView, backView, leftView, rightView FileInput, rtx string, opts *GenMidModelOptions) (string, error) {
	if opts == nil {
		opts = NewGenMidModelOptions()
	}
	view := &View{}
	if opts.ModelID360 == "" && opts.SegmentModelID == "" {
		// Resolve main view (required)
		mainURL, err := c.resolveFile(mainView, false, rtx)
		if err != nil {
			return "", err
		}
		view.MainView = mainURL
		// Resolve back view
		if backView != nil {
			backURL, err := c.resolveFile(backView, false, rtx)
			if err != nil {
				return "", err
			}
			view.BackView = backURL
		}
		// Resolve left view
		if leftView != nil {
			leftURL, err := c.resolveFile(leftView, false, rtx)
			if err != nil {
				return "", err
			}
			view.LeftView = leftURL
		}
		// Resolve right view
		if rightView != nil {
			rightURL, err := c.resolveFile(rightView, false, rtx)
			if err != nil {
				return "", err
			}
			view.RightView = rightURL
		}
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeImgTo3DMid, nil, rtx)
	if err != nil {
		return "", err
	}

	imgParams := map[string]interface{}{
		"algorithm_model":     resolvedModel,
		"output_model_format": opts.OutputModelFormat,
		"face_type":           opts.FaceType,
	}
	if opts.ModelID360 != "" {
		imgParams["model_id_360"] = opts.ModelID360
	}
	if opts.SegmentModelID != "" {
		imgParams["segment_model_id"] = opts.SegmentModelID
	}
	if opts.FaceNum != nil {
		imgParams["face_num"] = *opts.FaceNum
	}
	if opts.ModelSize != nil {
		imgParams["model_size"] = *opts.ModelSize
	}
	if opts.ComponentLabel != nil {
		imgParams["component_label"] = *opts.ComponentLabel
	}
	if opts.Skip360Preprocess != nil {
		imgParams["skip_360_preprocess"] = *opts.Skip360Preprocess
	}
	if opts.SkipRemoveBackGround != nil {
		imgParams["skip_remove_back_ground"] = *opts.SkipRemoveBackGround
	}
	if opts.GroupIDs != nil {
		groupIDsURL, err := c.resolveFile(opts.GroupIDs, false, rtx)
		if err != nil {
			return "", err
		}
		imgParams["group_ids"] = groupIDsURL
	}
	if opts.PartMeshPath != nil {
		partMeshURL, err := c.resolveFile(opts.PartMeshPath, false, rtx)
		if err != nil {
			return "", err
		}
		imgParams["part_mesh_path"] = partMeshURL
	}
	if opts.LabelToID != nil {
		labelToIDURL, err := c.resolveFile(opts.LabelToID, false, rtx)
		if err != nil {
			return "", err
		}
		imgParams["label_to_id"] = labelToIDURL
	}
	if opts.ServerType != nil {
		imgParams["server_type"] = *opts.ServerType
	}

	modelIDs, err := c.api.Gen3DModel(&Gen3DModelRequest{
		Name:      opts.Name,
		NodeType:  int(NodeTypeImgTo3DMid),
		Params:    map[string]interface{}{"image_gen_model_params": imgParams},
		InputView: view,
	}, rtx)
	if err != nil {
		return "", err
	}

	if len(modelIDs) > 0 {
		return modelIDs[0], nil
	}
	return "", nil
}

// GenLowModel generates a low-detail 3D model from images
// Simplified version using GenLowModelOptions
func (c *Client) GenLowModel(mainView FileInput, rtx string, opts *GenLowModelOptions) (string, error) {
	if opts == nil {
		opts = NewGenLowModelOptions()
	}

	view := &View{}

	mainURL, err := c.resolveFile(mainView, false, rtx)
	if err != nil {
		return "", err
	}
	view.MainView = mainURL

	if opts.BackView != nil {
		backURL, err := c.resolveFile(opts.BackView, false, rtx)
		if err != nil {
			return "", err
		}
		view.BackView = backURL
	}

	if opts.LeftView != nil {
		leftURL, err := c.resolveFile(opts.LeftView, false, rtx)
		if err != nil {
			return "", err
		}
		view.LeftView = leftURL
	}

	if opts.RightView != nil {
		rightURL, err := c.resolveFile(opts.RightView, false, rtx)
		if err != nil {
			return "", err
		}
		view.RightView = rightURL
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeImgTo3DLow, nil, rtx)
	if err != nil {
		return "", err
	}

	imgParams := map[string]interface{}{
		"algorithm_model":     resolvedModel,
		"output_model_format": opts.OutputModelFormat,
		"face_type":           opts.FaceType,
	}
	if opts.FaceNum != nil {
		imgParams["face_num"] = *opts.FaceNum
	}

	modelIDs, err := c.api.Gen3DModel(&Gen3DModelRequest{
		Name:      opts.Name,
		NodeType:  int(NodeTypeImgTo3DLow),
		Params:    map[string]interface{}{"image_gen_model_params": imgParams},
		InputView: view,
	}, rtx)
	if err != nil {
		return "", err
	}

	if len(modelIDs) > 0 {
		return modelIDs[0], nil
	}
	return "", nil
}

// GenMeshRefine performs mesh refinement/optimization
// Simplified version using GenMeshRefineOptions
func (c *Client) GenMeshRefine(modelPath FileInput, rtx string, opts *GenMeshRefineOptions) (string, error) {
	if opts == nil {
		opts = NewGenMeshRefineOptions()
	}

	cosURL, err := c.resolveModelFile(modelPath, false, rtx)
	if err != nil {
		return "", err
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeMeshRefine, nil, rtx)
	if err != nil {
		return "", err
	}

	params := map[string]interface{}{
		"algorithm_model":    resolvedModel,
		"input_model_format": opts.InputModelFormat,
	}
	if opts.Mode != nil {
		params["mode"] = *opts.Mode
	}
	if opts.FaceNum != nil {
		params["face_num"] = *opts.FaceNum
	}
	if opts.ColorModel != nil {
		colorURL, err := c.resolveModelFile(opts.ColorModel, false, rtx)
		if err != nil {
			return "", err
		}
		params["color_model"] = colorURL
	}
	if opts.BaseColorImage != nil {
		imageURL, err := c.resolveFile(opts.BaseColorImage, false, rtx)
		if err != nil {
			return "", err
		}
		params["basecolor_image"] = imageURL
	}

	modelIDs, err := c.api.Gen3DModel(&Gen3DModelRequest{
		Name:       opts.Name,
		NodeType:   int(NodeTypeMeshRefine),
		Params:     map[string]interface{}{"mesh_refine_params": params},
		InputModel: cosURL,
	}, rtx)
	if err != nil {
		return "", err
	}

	if len(modelIDs) > 0 {
		return modelIDs[0], nil
	}
	return "", nil
}

// GenRetopology performs re-topology on a model
// Simplified version using GenRetopologyOptions
func (c *Client) GenRetopology(modelPath FileInput, rtx string, opts *GenRetopologyOptions) (string, error) {
	if opts == nil {
		opts = NewGenRetopologyOptions()
	}

	cosURL, err := c.resolveModelFile(modelPath, false, rtx)
	if err != nil {
		return "", err
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeReTopology, nil, rtx)
	if err != nil {
		return "", err
	}

	params := map[string]interface{}{
		"algorithm_model":     resolvedModel,
		"output_model_format": opts.OutputModelFormat,
		"face_type":           opts.FaceType,
	}
	if opts.DetailLevel != nil {
		params["detail_level"] = *opts.DetailLevel
	}
	if opts.FaceNum != nil {
		params["face_num"] = *opts.FaceNum
	}
	if opts.SmoothStrength != nil {
		params["smooth_strength"] = *opts.SmoothStrength
	}
	if opts.DisableNormalization != nil {
		params["disable_normalization"] = *opts.DisableNormalization
	}

	modelIDs, err := c.api.Gen3DModel(&Gen3DModelRequest{
		Name:          opts.Name,
		NodeType:      int(NodeTypeReTopology),
		Params:        map[string]interface{}{"re_topology_params": params},
		ParentModelID: opts.ParentModelID,
		InputModel:    cosURL,
	}, rtx)
	if err != nil {
		return "", err
	}

	if len(modelIDs) > 0 {
		return modelIDs[0], nil
	}
	return "", nil
}

// GenRTPConnected creates a re-topology connected-component task (node_type=19).
// It is the first stage of the two-stage VISVISE (VV) re-topology flow: the task
// produces the connected-component meshes and the grouping data files (the artifact
// is returned in the asset's output_model zip).
//
// After the artifact is edited on the frontend, call SaveRTPConnected to save it and
// use the returned model_id as the parent_model_id of GenRetopology (second stage).
func (c *Client) GenRTPConnected(modelPath FileInput, rtx string, opts *GenRTPConnectedOptions) (string, error) {
	if opts == nil {
		opts = NewGenRTPConnectedOptions()
	}

	cosURL, err := c.resolveModelFile(modelPath, false, rtx)
	if err != nil {
		return "", err
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeReTopologyConnected, nil, rtx)
	if err != nil {
		return "", err
	}
	params := map[string]interface{}{
		"algorithm_model": resolvedModel,
	}
	modelIDs, err := c.api.Gen3DModel(&Gen3DModelRequest{
		Name:       opts.Name,
		NodeType:   int(NodeTypeReTopologyConnected),
		Params:     map[string]interface{}{"re_topology_params": params},
		InputModel: cosURL,
	}, rtx)
	if err != nil {
		return "", err
	}

	if len(modelIDs) > 0 {
		return modelIDs[0], nil
	}
	return "", nil
}

// SaveRTPConnected saves the edited connected-component artifact as a new
// re-topology connected-component asset (node_type=19).
// It is a synchronous interface: on success a new model_id is returned and the asset
// is created in the generated state (status=3), no polling needed.
//
// modelID: the first-stage (connected-component grouping) asset ID.
// outputModel: the connected-component artifact zip; a local path is uploaded to the
// current account's COS directory automatically, a COS URL is used as is.
// name: the name of the new asset.
func (c *Client) SaveRTPConnected(modelID string, outputModel FileInput, name string, rtx string) (string, error) {
	outputURL, err := c.resolveFile(outputModel, false, rtx)
	if err != nil {
		return "", err
	}

	result, err := c.api.SaveRTPConnected(modelID, outputURL, name, rtx)
	if err != nil {
		return "", err
	}
	if result == nil {
		return "", nil
	}
	return result.ModelID, nil
}

// GenLOD generates LOD (Level of Detail) models
// Simplified version using GenLODOptions
func (c *Client) GenLOD(modelPath FileInput, reduceFaces []ReduceFace, rtx string, opts *GenLODOptions) ([]string, error) {
	if opts == nil {
		opts = NewGenLODOptions()
	}

	cosURL, err := c.resolveModelFile(modelPath, false, rtx)
	if err != nil {
		return nil, err
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeLOD, nil, rtx)
	if err != nil {
		return nil, err
	}

	reduceFacesData := make([]map[string]interface{}, len(reduceFaces))
	for i, rf := range reduceFaces {
		reduceFacesData[i] = rf.ToMap()
	}

	return c.api.Gen3DModel(&Gen3DModelRequest{
		Name:     opts.Name,
		NodeType: int(NodeTypeLOD),
		Params: map[string]interface{}{"lod_params": map[string]interface{}{
			"algorithm_model":     resolvedModel,
			"output_model_format": opts.OutputModelFormat,
			"reduce_faces":        reduceFacesData,
			"gen_times":           opts.GenTimes,
			"enable_qc":           opts.EnableQC,
		}},
		InputModel: cosURL,
	}, rtx)
}

// GenUV performs UV unwrapping on a model
// Simplified version using GenUVOptions
func (c *Client) GenUV(modelPath FileInput, rtx string, opts *GenUVOptions) (string, error) {
	if opts == nil {
		opts = NewGenUVOptions()
	}

	cosURL, err := c.resolveModelFile(modelPath, false, rtx)
	if err != nil {
		return "", err
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeUV, nil, rtx)
	if err != nil {
		return "", err
	}

	uvParams := map[string]interface{}{
		"algorithm_model":     resolvedModel,
		"output_model_format": opts.OutputModelFormat,
	}
	if opts.EnableAutoSmoothing != nil {
		uvParams["enable_auto_smoothing"] = *opts.EnableAutoSmoothing
	}
	if opts.LightmapResolution != nil {
		uvParams["lightmap_resolution"] = *opts.LightmapResolution
	}
	if opts.UvIslandPadding != nil {
		uvParams["uv_island_padding"] = *opts.UvIslandPadding
	}
	if opts.PackIntoSameUvSpace != nil {
		uvParams["pack_into_same_uv_space"] = *opts.PackIntoSameUvSpace
	}
	if opts.UvOverlap != nil {
		uvParams["uv_overlap"] = *opts.UvOverlap
	}

	modelIDs, err := c.api.Gen3DModel(&Gen3DModelRequest{
		Name:       opts.Name,
		NodeType:   int(NodeTypeUV),
		Params:     map[string]interface{}{"uv_params": uvParams},
		InputModel: cosURL,
	}, rtx)
	if err != nil {
		return "", err
	}

	if len(modelIDs) > 0 {
		return modelIDs[0], nil
	}
	return "", nil
}

// GenTexture generates textures for a model
// Simplified version using GenTextureOptions
func (c *Client) GenTexture(modelPath FileInput, rtx string, opts *GenTextureOptions) (string, error) {
	if opts == nil {
		opts = NewGenTextureOptions()
	}

	mainViewURL := ""
	if opts.InputView != nil {
		mainViewURL = opts.InputView.MainView
	}
	if mainViewURL == "" && opts.Prompt == "" {
		return "", errors.New("gen_texture requires either input_view.main_view or prompt")
	}

	cosURL, err := c.resolveModelFile(modelPath, false, rtx)
	if err != nil {
		return "", err
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeTexture, nil, rtx)
	if err != nil {
		return "", err
	}

	texParams := map[string]interface{}{
		"algorithm_model": resolvedModel,
	}
	if opts.Resolution != nil {
		texParams["resolution"] = *opts.Resolution
	}
	if opts.UnwarpUV != nil {
		texParams["unwarp_uv"] = *opts.UnwarpUV
	}
	if opts.Prompt != "" {
		texParams["prompt"] = opts.Prompt
	}

	var resolvedView *View
	if opts.InputView != nil {
		resolvedView = &View{}
		if opts.InputView.MainView != "" {
			url, err := c.resolveFile(opts.InputView.MainView, false, rtx)
			if err != nil {
				return "", err
			}
			resolvedView.MainView = url
		}
		if opts.InputView.BackView != "" {
			url, err := c.resolveFile(opts.InputView.BackView, false, rtx)
			if err != nil {
				return "", err
			}
			resolvedView.BackView = url
		}
		if opts.InputView.LeftView != "" {
			url, err := c.resolveFile(opts.InputView.LeftView, false, rtx)
			if err != nil {
				return "", err
			}
			resolvedView.LeftView = url
		}
		if opts.InputView.RightView != "" {
			url, err := c.resolveFile(opts.InputView.RightView, false, rtx)
			if err != nil {
				return "", err
			}
			resolvedView.RightView = url
		}
	}

	modelIDs, err := c.api.Gen3DModel(&Gen3DModelRequest{
		Name:       opts.Name,
		NodeType:   int(NodeTypeTexture),
		Params:     map[string]interface{}{"tex_params": texParams},
		InputView:  resolvedView,
		InputModel: cosURL,
	}, rtx)
	if err != nil {
		return "", err
	}

	if len(modelIDs) > 0 {
		return modelIDs[0], nil
	}
	return "", nil
}

// GenRigging performs skeleton rigging on a model
// Simplified version using GenRiggingOptions
func (c *Client) GenRigging(modelPath FileInput, rtx string, opts *GenRiggingOptions) (string, error) {
	if opts == nil {
		opts = NewGenRiggingOptions()
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeRigging, nil, rtx)
	if err != nil {
		return "", err
	}
	if opts.MeshCategory == MeshCategoryHumanoid && opts.AlgoScenario == nil {
		opts = opts.SetAlgoScenario(RiggingAlgoScenarioAutoGen)
	}
	config := map[string]interface{}{
		"mesh_category": opts.MeshCategory,
		"algo_name":     resolvedModel,
		"generate_root": opts.GenerateRoot,
		"temperature":   opts.Temperature,
		"num_beams":     opts.NumBeams,
		"algo_scenario": opts.AlgoScenario,
	}

	selection := map[string]interface{}{}
	if len(opts.MeshNames) > 0 {
		selection["mesh_names"] = opts.MeshNames
	}

	jsonData := map[string]interface{}{
		"config":    config,
		"selection": selection,
	}

	zipBytes, fileName, err := c.buildModelZip(modelPath, jsonData, "")
	if err != nil {
		return "", err
	}

	cosURL, err := c.uploadBytes(zipBytes, fileName, false, rtx)
	if err != nil {
		return "", err
	}

	goRiggingParams := map[string]interface{}{
		"algorithm_model": resolvedModel,
	}
	if opts.TemplateSkeleton != nil {
		skeletonURL, err := c.resolveModelFile(opts.TemplateSkeleton, false, rtx)
		if err != nil {
			return "", err
		}
		goRiggingParams["template_skeleton"] = skeletonURL
	}
	if opts.EnableAutoSkinning != nil {
		goRiggingParams["enable_auto_skinning"] = *opts.EnableAutoSkinning
	}

	modelIDs, err := c.api.Gen3DModel(&Gen3DModelRequest{
		Name:       opts.Name,
		NodeType:   int(NodeTypeRigging),
		Params:     map[string]interface{}{"go_rigging_params": goRiggingParams},
		InputModel: cosURL,
	}, rtx)
	if err != nil {
		return "", err
	}

	if len(modelIDs) > 0 {
		return modelIDs[0], nil
	}
	return "", nil
}

// GenSkinning performs skinning on a rigged model
// Simplified version using GenSkinningOptions
func (c *Client) GenSkinning(modelPath FileInput, rtx string, opts *GenSkinningOptions) (string, error) {
	if opts == nil {
		return "", errors.New("gen_skinning requires opts with mesh_names and joint_names")
	}

	if len(opts.MeshNames) == 0 || len(opts.JointNames) == 0 {
		return "", errors.New("gen_skinning requires mesh_names and joint_names")
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeSkinning, nil, rtx)
	if err != nil {
		return "", err
	}

	jsonData := map[string]interface{}{
		"config": map[string]interface{}{
			"algo_name": resolvedModel,
		},
		"selection": map[string]interface{}{
			"mesh_names":  opts.MeshNames,
			"joint_names": opts.JointNames,
		},
	}

	zipBytes, fileName, err := c.buildModelZip(modelPath, jsonData, "")
	if err != nil {
		return "", err
	}

	cosURL, err := c.uploadBytes(zipBytes, fileName, false, rtx)
	if err != nil {
		return "", err
	}

	modelIDs, err := c.api.Gen3DModel(&Gen3DModelRequest{
		Name:       opts.Name,
		NodeType:   int(NodeTypeSkinning),
		Params:     map[string]interface{}{},
		InputModel: cosURL,
	}, rtx)
	if err != nil {
		return "", err
	}

	if len(modelIDs) > 0 {
		return modelIDs[0], nil
	}
	return "", nil
}

// GenVideoMotion generates animation from video
// Simplified version using GenVideoMotionOptions
func (c *Client) GenVideoMotion(modelPath, videoPath FileInput, rtx string, opts *GenVideoMotionOptions) (string, error) {
	if opts == nil {
		opts = NewGenVideoMotionOptions()
	}

	modelURL, err := c.resolveModelFile(modelPath, false, rtx)
	if err != nil {
		return "", err
	}

	videoURL, err := c.resolveFile(videoPath, false, rtx)
	if err != nil {
		return "", err
	}

	subType := int(AnimationSubTypeVideo)
	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeAnimation, &subType, rtx)
	if err != nil {
		return "", err
	}

	framing := map[string]interface{}{
		"algorithm_model":     resolvedModel,
		"output_model_format": opts.OutputModelFormat,
	}
	if opts.WithHand != nil {
		framing["with_hand"] = *opts.WithHand
	}
	if opts.MultipleTrack != nil {
		framing["multiple_track"] = *opts.MultipleTrack
	}
	if len(opts.RotateAxisAngle) == 3 {
		framing["rotate_axis_angle"] = opts.RotateAxisAngle
	}

	modelIDs, err := c.api.Gen3DModel(&Gen3DModelRequest{
		Name:       opts.Name,
		NodeType:   int(NodeTypeAnimation),
		Params:     map[string]interface{}{"framing_ai_params": framing},
		InputModel: modelURL,
		InputVideo: videoURL,
	}, rtx)
	if err != nil {
		return "", err
	}

	if len(modelIDs) > 0 {
		return modelIDs[0], nil
	}
	return "", nil
}

// GenTextMotion generates animation from text prompts
// Simplified version using GenTextMotionOptions
func (c *Client) GenTextMotion(modelPath FileInput, rtx string, opts *GenTextMotionOptions) ([]string, error) {
	if opts == nil {
		opts = NewGenTextMotionOptions()
	}

	modelURL, err := c.resolveModelFile(modelPath, false, rtx)
	if err != nil {
		return nil, err
	}

	subType := int(AnimationSubTypeText)
	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeAnimation, &subType, rtx)
	if err != nil {
		return nil, err
	}

	framing := map[string]interface{}{
		"algorithm_model":     resolvedModel,
		"output_model_format": opts.OutputModelFormat,
	}
	if len(opts.Segments) > 0 {
		// segments 优先：以多段为准，忽略 prompt
		segments := make([]map[string]interface{}, len(opts.Segments))
		for i, seg := range opts.Segments {
			segments[i] = seg.ToMap()
		}
		framing["segments"] = segments
	} else {
		if opts.Prompt == "" {
			return nil, errors.New("gen_text_motion requires either prompt (single-segment) or segments (multi-segment)")
		}
		framing["prompt"] = opts.Prompt
		// duration 仅在单段 prompt 模式下生效
		if opts.Duration != nil {
			framing["duration"] = *opts.Duration
		}
	}
	if opts.EnableRewrite != nil {
		framing["enable_rewrite"] = *opts.EnableRewrite
	}
	if opts.EnableLoop != nil {
		framing["enable_loop"] = *opts.EnableLoop
	}
	if opts.LoopFrames != nil {
		framing["loop_frames"] = *opts.LoopFrames
	}
	if opts.RootPositionHardConstraint != nil {
		framing["root_position_hard_constraint"] = *opts.RootPositionHardConstraint
	}
	if opts.RootHeadingHardConstraint != nil {
		framing["root_heading_hard_constraint"] = *opts.RootHeadingHardConstraint
	}
	if opts.KeyframeHardConstraint != nil {
		framing["keyframe_hard_constraint"] = *opts.KeyframeHardConstraint
	}
	if !isEmptyFileInput(opts.PoseModelURL) {
		poseModelURL, err := c.resolveFile(opts.PoseModelURL, false, rtx)
		if err != nil {
			return nil, err
		}
		framing["pose_model_url"] = poseModelURL
	}

	return c.api.Gen3DModel(&Gen3DModelRequest{
		Name:       opts.Name,
		NodeType:   int(NodeTypeAnimation),
		Params:     map[string]interface{}{"framing_ai_params": framing},
		InputModel: modelURL,
	}, rtx)
}

// GenPose generates poses from reference images
// Simplified version using GenPoseOptions
func (c *Client) GenPose(modelPath FileInput, inputImages []FileInput, rtx string, opts *GenPoseOptions) ([]string, error) {
	if opts == nil {
		opts = NewGenPoseOptions()
	}

	modelURL, err := c.resolveModelFile(modelPath, false, rtx)
	if err != nil {
		return nil, err
	}

	uploadedImages := make([]string, len(inputImages))
	for i, img := range inputImages {
		url, err := c.resolveFile(img, false, rtx)
		if err != nil {
			return nil, err
		}
		uploadedImages[i] = url
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeImgToPose, nil, rtx)
	if err != nil {
		return nil, err
	}

	return c.api.BatchGenPose(opts.Name, modelURL, uploadedImages, map[string]interface{}{
		"algorithm_model":     resolvedModel,
		"output_model_format": opts.OutputModelFormat,
	}, rtx)
}

// ImageCutout removes the background of the given images and returns the processed images.
// images 支持本地路径 / bytes / io.Reader / VISVISE 平台 COS URL，本地文件自动上传到当前账号的 COS 目录。
// mode=ImageCutoutModeBox（3）时需通过 opts 指定 boxes 或 polygons（二者互斥）。
// 同步接口，不创建模型资产；参数校验由服务端完成。
//
// 示例（自动抠图）：
//
//	result, err := client.ImageCutout([]visvise.FileInput{"a.png"}, visvise.ImageCutoutModeDirect, "rtx", nil)
//
// 示例（按多边形抠图）：
//
//	opts := visvise.NewImageCutoutOptions().
//		SetPolygons([]visvise.ImageCutoutPolygonGroup{{
//			Index:        0,
//			MaterialType: "opaque",
//			Mode:         "low_poly",
//			Polygons: []visvise.ImageCutoutPolygon{{
//				Outer: []visvise.ImageCutoutPoint{
//					{X: 100, Y: 80}, {X: 900, Y: 80}, {X: 900, Y: 920}, {X: 100, Y: 920},
//				},
//			}},
//		}})
//	result, err := client.ImageCutout([]visvise.FileInput{"a.png"}, visvise.ImageCutoutModeBox, "rtx", opts)
func (c *Client) ImageCutout(
	images []FileInput,
	mode ImageCutoutMode,
	rtx string,
	opts *ImageCutoutOptions,
) (*ImageCutoutResult, error) {
	if opts == nil {
		opts = NewImageCutoutOptions()
	}

	uploadedImages := make([]string, len(images))
	for i, img := range images {
		url, err := c.resolveFile(img, false, rtx)
		if err != nil {
			return nil, err
		}
		uploadedImages[i] = url
	}

	return c.api.ImageCutout(uploadedImages, mode, opts.Boxes, opts.Polygons, rtx)
}

// ThinkingCallback is a callback function for SSE thinking events
type ThinkingCallback func(string)

// GenSegment2D performs 2D segmentation (SSE streaming interface)
// Simplified version using GenSegment2DOptions
//
// Note: the returned model id only guarantees the asset was pre-created, not that the
// segmentation finished. If the SSE stream is interrupted (gateway idle read timeout,
// server restart, ...), this returns before the "reply" event while the task keeps
// running on the server — call WaitModel to confirm the status before using it.
func (c *Client) GenSegment2D(modelID360 string, rtx string, opts *GenSegment2DOptions) (string, error) {
	if opts == nil {
		opts = NewGenSegment2DOptions()
	}

	if modelID360 == "" && opts.InputView == nil {
		return "", errors.New("gen_segment_2d requires either model_id_360 or input_view")
	}

	var resolvedView *View
	if opts.InputView != nil {
		resolvedView = &View{}
		if opts.InputView.MainView != "" {
			url, err := c.resolveFile(opts.InputView.MainView, false, rtx)
			if err != nil {
				return "", err
			}
			resolvedView.MainView = url
		}
		if opts.InputView.BackView != "" {
			url, err := c.resolveFile(opts.InputView.BackView, false, rtx)
			if err != nil {
				return "", err
			}
			resolvedView.BackView = url
		}
		if opts.InputView.LeftView != "" {
			url, err := c.resolveFile(opts.InputView.LeftView, false, rtx)
			if err != nil {
				return "", err
			}
			resolvedView.LeftView = url
		}
		if opts.InputView.RightView != "" {
			url, err := c.resolveFile(opts.InputView.RightView, false, rtx)
			if err != nil {
				return "", err
			}
			resolvedView.RightView = url
		}
		if opts.InputView.TopView != "" {
			url, err := c.resolveFile(opts.InputView.TopView, false, rtx)
			if err != nil {
				return "", err
			}
			resolvedView.TopView = url
		}
		if opts.InputView.BottomView != "" {
			url, err := c.resolveFile(opts.InputView.BottomView, false, rtx)
			if err != nil {
				return "", err
			}
			resolvedView.BottomView = url
		}
	}

	resolvedModel, err := c.resolveAlgorithmModel(opts.AlgorithmModel, NodeTypeSegment2D, nil, rtx)
	if err != nil {
		return "", err
	}

	// 拆解 plan 为 json 文件，支持本地路径（自动上传）/ bytes / Reader / COS URL
	resolvedPlan, err := c.resolveDecompositionPlan(opts.DecompositionPlan, rtx)
	if err != nil {
		return "", err
	}

	params := &SegmentParams{
		Skip360Preprocess:    opts.Skip360Preprocess,
		SkipRemoveBackground: opts.SkipRemoveBackground,
		DecompositionPlan:    resolvedPlan,
	}
	iter, err := c.api.InitSegment(opts.Name, resolvedModel, modelID360, resolvedView, opts.SplitType, params, opts.ReadTimeout, rtx)
	if err != nil {
		return "", err
	}
	defer iter.Close()

	var newModelID string

	for {
		event, err := iter.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}

		switch event.Event {
		case "pre_create":
			if m, ok := event.Data.(map[string]interface{}); ok {
				if id, ok := m["model_id"].(string); ok {
					newModelID = id
					log.Printf("gen_segment_2d: pre_create model_id=%s", newModelID)
				}
			}
		case "thinking":
			if event.Data != nil {
				if s, ok := event.Data.(string); ok {
					log.Printf("gen_segment_2d thinking: %s", s)
					if opts.OnThinking != nil {
						opts.OnThinking(s)
					}
				}
			}
		case "reply":
			log.Printf("gen_segment_2d: reply received, complete")
			goto done
		case "error":
			var msg string
			var code int = -1
			if m, ok := event.Data.(map[string]interface{}); ok {
				if s, ok := m["msg"].(string); ok {
					msg = s
				}
				if f, ok := m["code"].(float64); ok {
					code = int(f)
				}
			} else {
				msg = fmt.Sprintf("%v", event.Data)
			}
			return "", NewModelGenerationError(
				fmt.Sprintf("2D segmentation failed: %s", msg),
				code,
				newModelID,
				"",
			)
		}
	}

done:
	if newModelID == "" {
		return "", NewModelGenerationError("2D segmentation did not return model_id", -1, "", "")
	}
	return newModelID, nil
}

// ══════════════════════════════════════════════════════════════════════════
// 2D split re-edit operations
// ══════════════════════════════════════════════════════════════════════════

// BeginSegment enters the segment state and specifies the component to split.
func (c *Client) BeginSegment(clientID string, componentLabel int32, viewType SegmentViewType, rtx string) (*OperatorResult, error) {
	return c.api.BeginSegment(clientID, componentLabel, viewType, rtx)
}

// SegmentComponent marks the region to split out in the segment state (repeatable).
func (c *Client) SegmentComponent(clientID string, viewType SegmentViewType, addPixels, removePixels []*Pixel, rects []*Rect, rtx string) (*OperatorResult, error) {
	return c.api.SegmentComponent(clientID, viewType, addPixels, removePixels, rects, rtx)
}

// ConfirmSegment finalizes the current segmentation result.
func (c *Client) ConfirmSegment(clientID string, viewType SegmentViewType, rtx string) (*OperatorResult, error) {
	return c.api.ConfirmSegment(clientID, viewType, rtx)
}

// CancelSegment cancels the current segmentation and reverts to the pre-segment state.
func (c *Client) CancelSegment(clientID string, viewType SegmentViewType, rtx string) (*OperatorResult, error) {
	return c.api.CancelSegment(clientID, viewType, rtx)
}

// MergeComponent merges multiple components into one connected component.
func (c *Client) MergeComponent(clientID string, componentLabels []int32, viewType SegmentViewType, rtx string) (*MultiViewSegmentResult, error) {
	return c.api.MergeComponent(clientID, componentLabels, viewType, rtx)
}

// AutoMergeComponent automatically merges all adjacent connected components.
func (c *Client) AutoMergeComponent(clientID string, rtx string) (*MultiViewSegmentResult, error) {
	return c.api.AutoMergeComponent(clientID, rtx)
}

// BoundaryAdjust adjusts a component boundary via a painted mask region.
func (c *Client) BoundaryAdjust(clientID string, viewType SegmentViewType, componentLabel int32, paintMask string, rtx string) (*OperatorResult, error) {
	return c.api.BoundaryAdjust(clientID, viewType, componentLabel, paintMask, rtx)
}

// RenameComponent renames a component, syncing across all views in the four-view stage.
func (c *Client) RenameComponent(clientID string, viewType SegmentViewType, componentLabel int32, newName string, rtx string) (*MultiViewSegmentResult, error) {
	return c.api.RenameComponent(clientID, viewType, componentLabel, newName, rtx)
}

// SaveSegment persists the current segmentation result as a standalone 2D split asset
// (node_type=14). If algorithmModel is empty, the first available 2D split model is
// auto-selected.
func (c *Client) SaveSegment(clientID string, name string, algorithmModel string, openedModelID string, rtx string) (*ModelInfo, error) {
	resolvedModel, err := c.resolveAlgorithmModel(algorithmModel, NodeTypeSegment2D, nil, rtx)
	if err != nil {
		return nil, err
	}
	return c.api.SaveSegment(clientID, name, resolvedModel, openedModelID, rtx)
}

// OpenSegment opens a saved 2D split asset for re-editing, returning a new client_id.
func (c *Client) OpenSegment(modelID string, rtx string) (*MultiViewSegmentResult, error) {
	return c.api.OpenSegment(modelID, rtx)
}

// RegenerateModel regenerates an existing model asset in place.
// Only node_type=AUTO_LUV (2UV, NodeTypeAutoLUV) assets are supported.
// Regeneration overwrites in place and increments redo_count; no new model_id is returned.
// If params is nil, the server reuses the asset's previous generation parameters.
func (c *Client) RegenerateModel(modelID string, params map[string]interface{}, rtx string) error {
	return c.api.RegenerateModel(modelID, params, rtx)
}

// UploadFile uploads a local file to COS and returns the COS URL
func (c *Client) UploadFile(path string, filename string, isTemp bool, rtx string) (string, error) {
	return c.uploadFile(path, filename, isTemp, rtx)
}

// CondPartAutofit 裸模拆分：把原始模型中的指定部件替换为对应的裸模，输出合并后的模型。
// originalPartMesh / refMesh 支持本地路径（自动上传到当前账号 COS 目录）、COS URL 或二进制内容。
// 同步接口，服务端算法最长 5 分钟，请把客户端超时调大（建议 SetTimeout(360)）。
func (c *Client) CondPartAutofit(
	originalPartMesh FileInput,
	refMesh FileInput,
	replacePartNames map[string]string,
	rtx string,
) (*CondPartAutofitResult, error) {
	originalURL, err := c.resolveFile(originalPartMesh, false, rtx)
	if err != nil {
		return nil, err
	}
	refURL, err := c.resolveFile(refMesh, false, rtx)
	if err != nil {
		return nil, err
	}
	return c.api.CondPartAutofit(originalURL, refURL, replacePartNames, rtx)
}

// ModelAutoMerge 模型自动合并：将拆分得到的部件 mesh 合并为一个完整模型。
// originalPartMesh 支持本地路径 / COS URL / 二进制内容（服务端要求 .zip 压缩包）；
// refMesh 可选，为空时只做部件合并，不使用参考模型补齐缺失部件。
func (c *Client) ModelAutoMerge(
	originalPartMesh FileInput,
	refMesh FileInput,
	supportRotate bool,
	rtx string,
) (*ModelAutoMergeResult, error) {
	originalURL, err := c.resolveFile(originalPartMesh, false, rtx)
	if err != nil {
		return nil, err
	}

	refURL := ""
	if !isEmptyFileInput(refMesh) {
		refURL, err = c.resolveFile(refMesh, false, rtx)
		if err != nil {
			return nil, err
		}
	}
	return c.api.ModelAutoMerge(originalURL, refURL, supportRotate, rtx)
}

// isEmptyFileInput 判断文件输入是否为空（nil 或空字符串），用于处理可选文件参数
func isEmptyFileInput(source FileInput) bool {
	if source == nil {
		return true
	}
	if s, ok := source.(string); ok {
		return s == ""
	}
	return false
}
