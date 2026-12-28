package visvise

// Gen360Options defines optional parameters for Gen360 (node_type=7).
// 字段与后端 ImageGen360Params 保持一一对应；SDK 不做参数校验，取值合法性由服务端校验。
type Gen360Options struct {
	Name           string // optional, task name (auto-generated if empty)
	AlgorithmModel string // optional, algorithm model name; auto-selected if empty
	// EnableAPose 是否标准化 A-Pose（默认 false）
	EnableAPose *bool
	// Prompt 文本提示词
	Prompt string
	// Style 风格类型（仅 VISVISE 自研模型支持），可选值：
	// GRAY_MODEL / PHOTOREAL / Q_TOON / PIXEL
	Style string
	// EnableHeadRefinement 是否开启脸部增强
	EnableHeadRefinement *bool
	// AspectRatio 画面比例
	AspectRatio string
	// EnableBackgroundRemoval 是否开启去背景
	EnableBackgroundRemoval *bool
	// Seed 随机种子（不传则由算法随机生成）
	Seed *int64
	// ExtraReferences 参考图列表，图片在 Gen360 中自动上传
	ExtraReferences []ImageGen360ExtraReference
	// Revision 续改参数，views 图片在 Gen360 中自动上传
	Revision *ImageGen360Revision
	// Enable15Deg 是否矫正透视
	Enable15Deg *bool
	// BackView 背视图，用于提升生成质量
	BackView FileInput
	// LeftView 左视图
	LeftView FileInput
	// RightView 右视图
	RightView FileInput
	// EnableBoxGuidedMatte 是否开启box引导matte
	EnableBoxGuidedMatte *bool
}

// NewGen360Options creates Gen360Options with common defaults
func NewGen360Options() *Gen360Options {
	return &Gen360Options{
		Name: "gen_360",
	}
}

// SetName sets the task name
func (o *Gen360Options) SetName(name string) *Gen360Options {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *Gen360Options) SetAlgorithmModel(model string) *Gen360Options {
	o.AlgorithmModel = model
	return o
}

// SetEnableAPose enables A-Pose generation
func (o *Gen360Options) SetEnableAPose(enable bool) *Gen360Options {
	o.EnableAPose = &enable
	return o
}

// SetPrompt sets the text prompt
func (o *Gen360Options) SetPrompt(prompt string) *Gen360Options {
	o.Prompt = prompt
	return o
}

// SetStyle sets the style type
func (o *Gen360Options) SetStyle(style string) *Gen360Options {
	o.Style = style
	return o
}

// SetEnableHeadRefinement enables head (face) refinement
func (o *Gen360Options) SetEnableHeadRefinement(enable bool) *Gen360Options {
	o.EnableHeadRefinement = &enable
	return o
}

// SetAspectRatio sets the aspect ratio of the generated views
func (o *Gen360Options) SetAspectRatio(aspectRatio string) *Gen360Options {
	o.AspectRatio = aspectRatio
	return o
}

// SetEnableBackgroundRemoval enables background removal
func (o *Gen360Options) SetEnableBackgroundRemoval(enable bool) *Gen360Options {
	o.EnableBackgroundRemoval = &enable
	return o
}

// SetSeed sets the random seed
func (o *Gen360Options) SetSeed(seed int64) *Gen360Options {
	o.Seed = &seed
	return o
}

// SetExtraReferences sets the reference images, uploaded automatically in Gen360
func (o *Gen360Options) SetExtraReferences(refs []ImageGen360ExtraReference) *Gen360Options {
	o.ExtraReferences = refs
	return o
}

// SetRevision sets the revision parameters, views uploaded automatically in Gen360
func (o *Gen360Options) SetRevision(revision *ImageGen360Revision) *Gen360Options {
	o.Revision = revision
	return o
}

// SetEnable15Deg enables perspective correction
func (o *Gen360Options) SetEnable15Deg(enable bool) *Gen360Options {
	o.Enable15Deg = &enable
	return o
}

// SetBackView sets the back view
func (o *Gen360Options) SetBackView(view FileInput) *Gen360Options {
	o.BackView = view
	return o
}

// SetLeftView sets the left view
func (o *Gen360Options) SetLeftView(view FileInput) *Gen360Options {
	o.LeftView = view
	return o
}

// SetRightView sets the right view
func (o *Gen360Options) SetRightView(view FileInput) *Gen360Options {
	o.RightView = view
	return o
}

// SetEnableBoxGuidedMatte enables box-guided matte
func (o *Gen360Options) SetEnableBoxGuidedMatte(enable bool) *Gen360Options {
	o.EnableBoxGuidedMatte = &enable
	return o
}

// GenStyleTransferOptions defines optional parameters for GenStyleTransfer.
type GenStyleTransferOptions struct {
	Name           string    // optional, asset name (default "gen_style_transfer")
	AlgorithmModel string    // optional, algorithm model name; auto-selected if empty
	StyleType      StyleType // optional, style type (default StyleTypeGrayscale)
}

// NewGenStyleTransferOptions creates GenStyleTransferOptions with common defaults.
func NewGenStyleTransferOptions() *GenStyleTransferOptions {
	return &GenStyleTransferOptions{Name: "gen_style_transfer", StyleType: StyleTypeGrayscale}
}

// SetName sets the asset name.
func (o *GenStyleTransferOptions) SetName(name string) *GenStyleTransferOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model.
func (o *GenStyleTransferOptions) SetAlgorithmModel(model string) *GenStyleTransferOptions {
	o.AlgorithmModel = model
	return o
}

// SetStyleType sets the style type (default StyleTypeGrayscale).
func (o *GenStyleTransferOptions) SetStyleType(styleType StyleType) *GenStyleTransferOptions {
	o.StyleType = styleType
	return o
}

// GenPatterAutoRemoveOptions defines optional parameters for GenPatterAutoRemove.
type GenPatterAutoRemoveOptions struct {
	Name           string // optional, asset name (default "gen_patter_auto_remove")
	AlgorithmModel string // optional, algorithm model name; auto-selected if empty
}

// NewGenPatterAutoRemoveOptions creates GenPatterAutoRemoveOptions with common defaults.
func NewGenPatterAutoRemoveOptions() *GenPatterAutoRemoveOptions {
	return &GenPatterAutoRemoveOptions{Name: "gen_patter_auto_remove"}
}

// SetName sets the asset name.
func (o *GenPatterAutoRemoveOptions) SetName(name string) *GenPatterAutoRemoveOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model.
func (o *GenPatterAutoRemoveOptions) SetAlgorithmModel(model string) *GenPatterAutoRemoveOptions {
	o.AlgorithmModel = model
	return o
}

// GenHighModelOptions defines optional parameters for GenHighModel
type GenHighModelOptions struct {
	Name              string            // optional, task name (auto-generated if empty)
	AlgorithmModel    string            // optional, algorithm model name; auto-selected if empty
	OutputModelFormat OutputModelFormat // optional, output format (default fbx)
	FaceType          FaceType          // optional, face type (default triangle)
	FaceNum           *int              // optional, target face count (1000-1500000)
	EnablePbr         bool              // optional, enable PBR (default false)
	StrictMode        bool              // optional, force generation by target face count instead of adjusting by geometric error
	BackView          FileInput         // optional, back view to improve quality
	LeftView          FileInput         // optional, left view
	RightView         FileInput         // optional, right view
	SegmentModelID    string            // optional, 2D segmentation asset ID (single-part generation)
	ComponentLabel    *int32            // optional, target component label within the segmentation asset
	// 图生高模- vv模型 参数
	InputPkg        *string // optional, input pkg
	Seed            *int32  // optional, seed
	Verbose         *bool   // optional, verbose
	InputModel      *string // optional, input model
	Resolution      *string // optional, resolution
	Preparation     *string // optional, preparation
	PostprocessMode *string // optional, postprocess mode
	SculptMethod    *string // optional, sculpt method
}

// NewGenHighModelOptions creates GenHighModelOptions with common defaults
func NewGenHighModelOptions() *GenHighModelOptions {
	return &GenHighModelOptions{
		Name:              "gen_high_model",
		OutputModelFormat: OutputModelFormatFBX,
		FaceType:          FaceTypeTriangle,
	}
}

// SetName sets the task name
func (o *GenHighModelOptions) SetName(name string) *GenHighModelOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenHighModelOptions) SetAlgorithmModel(model string) *GenHighModelOptions {
	o.AlgorithmModel = model
	return o
}

// SetOutputModelFormat sets the output model format
func (o *GenHighModelOptions) SetOutputModelFormat(format OutputModelFormat) *GenHighModelOptions {
	o.OutputModelFormat = format
	return o
}

// SetFaceType sets the face type
func (o *GenHighModelOptions) SetFaceType(faceType FaceType) *GenHighModelOptions {
	o.FaceType = faceType
	return o
}

// SetFaceNum sets the target face count
func (o *GenHighModelOptions) SetFaceNum(faceNum int) *GenHighModelOptions {
	o.FaceNum = &faceNum
	return o
}

// SetEnablePbr sets whether to enable PBR texture generation (default false)
func (o *GenHighModelOptions) SetEnablePbr(enable bool) *GenHighModelOptions {
	o.EnablePbr = enable
	return o
}

// SetBackView sets the back view
func (o *GenHighModelOptions) SetBackView(view FileInput) *GenHighModelOptions {
	o.BackView = view
	return o
}

// SetLeftView sets the left view
func (o *GenHighModelOptions) SetLeftView(view FileInput) *GenHighModelOptions {
	o.LeftView = view
	return o
}

// SetStrictMode sets whether to force generation by target face count (instead of adjusting by geometric error)
func (o *GenHighModelOptions) SetStrictMode(strict bool) *GenHighModelOptions {
	o.StrictMode = strict
	return o
}

// SetRightView sets the right view
func (o *GenHighModelOptions) SetRightView(view FileInput) *GenHighModelOptions {
	o.RightView = view
	return o
}

// SetSegmentModelID sets the 2D segmentation asset ID for single-part generation.
// Requires ComponentLabel to be set as well.
func (o *GenHighModelOptions) SetSegmentModelID(id string) *GenHighModelOptions {
	o.SegmentModelID = id
	return o
}

// SetComponentLabel sets the target component label within the segmentation asset.
func (o *GenHighModelOptions) SetComponentLabel(label int32) *GenHighModelOptions {
	o.ComponentLabel = &label
	return o
}

// SetInputPkg sets the input pkg for the VV model
func (o *GenHighModelOptions) SetInputPkg(pkg string) *GenHighModelOptions {
	o.InputPkg = &pkg
	return o
}

// SetSeed sets the random seed for the VV model
func (o *GenHighModelOptions) SetSeed(seed int32) *GenHighModelOptions {
	o.Seed = &seed
	return o
}

// SetVerbose sets whether to enable verbose output for the VV model
func (o *GenHighModelOptions) SetVerbose(verbose bool) *GenHighModelOptions {
	o.Verbose = &verbose
	return o
}

// SetInputModel sets the input model for the VV model
func (o *GenHighModelOptions) SetInputModel(model string) *GenHighModelOptions {
	o.InputModel = &model
	return o
}

// SetResolution sets the output resolution for the VV model
func (o *GenHighModelOptions) SetResolution(resolution string) *GenHighModelOptions {
	o.Resolution = &resolution
	return o
}

// SetPreparation sets the preparation parameter for the VV model
func (o *GenHighModelOptions) SetPreparation(preparation string) *GenHighModelOptions {
	o.Preparation = &preparation
	return o
}

// SetPostprocessMode sets the postprocess mode for the VV model
func (o *GenHighModelOptions) SetPostprocessMode(mode string) *GenHighModelOptions {
	o.PostprocessMode = &mode
	return o
}

// SetSculptMethod sets the sculpt method for the VV model
func (o *GenHighModelOptions) SetSculptMethod(method string) *GenHighModelOptions {
	o.SculptMethod = &method
	return o
}

// GenMidModelOptions defines optional parameters for GenMidModel
type GenMidModelOptions struct {
	Name                 string            // optional, task name (auto-generated if empty)
	AlgorithmModel       string            // optional, algorithm model name
	OutputModelFormat    OutputModelFormat // optional, output format (default fbx)
	FaceType             FaceType          // optional, face type (default triangle)
	FaceNum              *int              // optional, target face count (0-30000, 0 = auto)
	SegmentModelID       string            // optional, 2D segmentation asset ID
	ModelID360           string            // optional, 360 model ID
	ComponentLabel       *int32            // optional, target component label within the segmentation asset
	GroupIDs             FileInput         // optional, custom part grouping NPZ file (final_group_ids.npz)
	PartMeshPath         FileInput         // optional, OBJ file containing all parts
	LabelToID            FileInput         // optional, part-name to part-id mapping JSON file
	ModelSize            *float64          // optional, expected model size in cm (mid model only, default 100.0)
	Skip360Preprocess    *bool             // optional, skip 360 preprocessing (default false)
	SkipRemoveBackGround *bool             // optional, skip remove background (default false)
	ServerType           *int              // optional, server type (default 0)
}

// NewGenMidModelOptions creates GenMidModelOptions with common defaults
func NewGenMidModelOptions() *GenMidModelOptions {
	return &GenMidModelOptions{
		Name:              "gen_mid_model",
		OutputModelFormat: OutputModelFormatFBX,
		FaceType:          FaceTypeTriangle,
	}
}

// SetName sets the task name
func (o *GenMidModelOptions) SetName(name string) *GenMidModelOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenMidModelOptions) SetAlgorithmModel(model string) *GenMidModelOptions {
	o.AlgorithmModel = model
	return o
}

// SetOutputModelFormat sets the output model format
func (o *GenMidModelOptions) SetOutputModelFormat(format OutputModelFormat) *GenMidModelOptions {
	o.OutputModelFormat = format
	return o
}

// SetFaceType sets the face type
func (o *GenMidModelOptions) SetFaceType(faceType FaceType) *GenMidModelOptions {
	o.FaceType = faceType
	return o
}

// SetFaceNum sets the target face count
func (o *GenMidModelOptions) SetFaceNum(faceNum int) *GenMidModelOptions {
	o.FaceNum = &faceNum
	return o
}

// SetSegmentModelID sets the 2D segmentation asset ID
func (o *GenMidModelOptions) SetSegmentModelID(id string) *GenMidModelOptions {
	o.SegmentModelID = id
	return o
}

// SetModelID360 sets the 360 model ID
func (o *GenMidModelOptions) SetModelID360(id string) *GenMidModelOptions {
	o.ModelID360 = id
	return o
}

// SetComponentLabel sets the target component label within the segmentation asset.
func (o *GenMidModelOptions) SetComponentLabel(label int32) *GenMidModelOptions {
	o.ComponentLabel = &label
	return o
}

// SetGroupIDs sets the custom part grouping NPZ file (final_group_ids.npz).
func (o *GenMidModelOptions) SetGroupIDs(groupIDs FileInput) *GenMidModelOptions {
	o.GroupIDs = groupIDs
	return o
}

// SetPartMeshPath sets the OBJ file containing all parts.
func (o *GenMidModelOptions) SetPartMeshPath(partMeshPath FileInput) *GenMidModelOptions {
	o.PartMeshPath = partMeshPath
	return o
}

// SetLabelToID sets the part-name to part-id mapping JSON file.
func (o *GenMidModelOptions) SetLabelToID(labelToID FileInput) *GenMidModelOptions {
	o.LabelToID = labelToID
	return o
}

// SetModelSize sets the expected generated model size in centimeters.
// Mid-poly only (node_type=11); the server falls back to 100.0 when unset.
func (o *GenMidModelOptions) SetModelSize(size float64) *GenMidModelOptions {
	o.ModelSize = &size
	return o
}

// SetSkip360Preprocess sets whether to skip 360 preprocess
func (o *GenMidModelOptions) SetSkip360Preprocess(skip bool) *GenMidModelOptions {
	o.Skip360Preprocess = &skip
	return o
}

// SetSkipRemoveBackGround sets whether to skip remove background
func (o *GenMidModelOptions) SetSkipRemoveBackGround(skip bool) *GenMidModelOptions {
	o.SkipRemoveBackGround = &skip
	return o
}

// SetServerType sets the target server type
func (o *GenMidModelOptions) SetServerType(serverType int) *GenMidModelOptions {
	o.ServerType = &serverType
	return o
}

// GenLowModelOptions defines optional parameters for GenLowModel
type GenLowModelOptions struct {
	Name              string            // optional, task name (auto-generated if empty)
	AlgorithmModel    string            // optional, algorithm model name
	OutputModelFormat OutputModelFormat // optional, output format (default fbx)
	FaceType          FaceType          // optional, face type (default triangle)
	BackView          FileInput         // optional, back view
	LeftView          FileInput         // optional, left view
	RightView         FileInput         // optional, right view
	FaceNum           *int              // optional, target face count (100-60000, 0 = auto)
}

// NewGenLowModelOptions creates GenLowModelOptions with common defaults
func NewGenLowModelOptions() *GenLowModelOptions {
	return &GenLowModelOptions{
		Name:              "gen_low_model",
		OutputModelFormat: OutputModelFormatFBX,
		FaceType:          FaceTypeTriangle,
	}
}

// SetName sets the task name
func (o *GenLowModelOptions) SetName(name string) *GenLowModelOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenLowModelOptions) SetAlgorithmModel(model string) *GenLowModelOptions {
	o.AlgorithmModel = model
	return o
}

// SetOutputModelFormat sets the output model format
func (o *GenLowModelOptions) SetOutputModelFormat(format OutputModelFormat) *GenLowModelOptions {
	o.OutputModelFormat = format
	return o
}

// SetFaceNum sets the target face count
func (o *GenLowModelOptions) SetFaceNum(faceNum int) *GenLowModelOptions {
	o.FaceNum = &faceNum
	return o
}

// SetFaceType sets the face type
func (o *GenLowModelOptions) SetFaceType(faceType FaceType) *GenLowModelOptions {
	o.FaceType = faceType
	return o
}

// SetBackView sets the back view
func (o *GenLowModelOptions) SetBackView(view FileInput) *GenLowModelOptions {
	o.BackView = view
	return o
}

// SetLeftView sets the left view
func (o *GenLowModelOptions) SetLeftView(view FileInput) *GenLowModelOptions {
	o.LeftView = view
	return o
}

// SetRightView sets the right view
func (o *GenLowModelOptions) SetRightView(view FileInput) *GenLowModelOptions {
	o.RightView = view
	return o
}

// GenMeshRefineOptions defines optional parameters for GenMeshRefine
type GenMeshRefineOptions struct {
	Name             string            // optional, task name (auto-generated if empty)
	AlgorithmModel   string            // optional, algorithm model name
	InputModelFormat OutputModelFormat // optional, input model format (default fbx)
	Mode             *MeshRefineMode   // optional, MeshRefineModeOptimize(1) or MeshRefineModeDensify(2)
	FaceNum          *int              // optional, target face count for optimize mode ((0,50000], 0 = auto)
	ColorModel       FileInput         // optional, color model for texture preservation
	BaseColorImage   FileInput         // optional, base color image for texture preservation
}

// NewGenMeshRefineOptions creates GenMeshRefineOptions with common defaults
func NewGenMeshRefineOptions() *GenMeshRefineOptions {
	return &GenMeshRefineOptions{
		Name:             "gen_mesh_refine",
		InputModelFormat: OutputModelFormatFBX,
	}
}

// SetName sets the task name
func (o *GenMeshRefineOptions) SetName(name string) *GenMeshRefineOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenMeshRefineOptions) SetAlgorithmModel(model string) *GenMeshRefineOptions {
	o.AlgorithmModel = model
	return o
}

// SetInputModelFormat sets the input model format
func (o *GenMeshRefineOptions) SetInputModelFormat(format OutputModelFormat) *GenMeshRefineOptions {
	o.InputModelFormat = format
	return o
}

// SetMode sets the refine mode
func (o *GenMeshRefineOptions) SetMode(mode MeshRefineMode) *GenMeshRefineOptions {
	o.Mode = &mode
	return o
}

// SetFaceNum sets the target face count for optimize mode ((0,50000], 0 = auto)
func (o *GenMeshRefineOptions) SetFaceNum(faceNum int) *GenMeshRefineOptions {
	o.FaceNum = &faceNum
	return o
}

// SetColorModel sets the color model
func (o *GenMeshRefineOptions) SetColorModel(model FileInput) *GenMeshRefineOptions {
	o.ColorModel = model
	return o
}

// SetBaseColorImage sets the base color image
func (o *GenMeshRefineOptions) SetBaseColorImage(image FileInput) *GenMeshRefineOptions {
	o.BaseColorImage = image
	return o
}

// GenRetopologyOptions defines optional parameters for GenRetopology (node_type=1)
type GenRetopologyOptions struct {
	Name              string            // optional, task name (auto-generated if empty)
	AlgorithmModel    string            // optional, algorithm model name
	OutputModelFormat OutputModelFormat // optional, output format (default fbx)
	FaceType          FaceType          // optional, face type (default quad)
	DetailLevel       *DetailLevel      // optional, for Hunyuan models: DetailLevel.LOW/MEDIUM/HIGH
	FaceNum           *int              // optional, for VISVISE models: target face count
	// SmoothStrength 平滑强度，当前只支持 0.0（不平滑）/ 1.0（完全平滑），不传默认 1.0
	SmoothStrength *float64
	// ParentModelID 父模型资产 ID：两段式自研（VV）重拓扑必传，
	// 指向第一段「重拓扑-连通体」资产（node_type=19）的 model_id
	ParentModelID        string
	DisableNormalization *bool // 输出模型是否禁用归一化，默认 false
}

// NewGenRetopologyOptions creates GenRetopologyOptions with common defaults
func NewGenRetopologyOptions() *GenRetopologyOptions {
	return &GenRetopologyOptions{
		Name:              "gen_retopology",
		OutputModelFormat: OutputModelFormatFBX,
		FaceType:          FaceTypeQuad,
	}
}

// SetName sets the task name
func (o *GenRetopologyOptions) SetName(name string) *GenRetopologyOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenRetopologyOptions) SetAlgorithmModel(model string) *GenRetopologyOptions {
	o.AlgorithmModel = model
	return o
}

// SetOutputModelFormat sets the output model format
func (o *GenRetopologyOptions) SetOutputModelFormat(format OutputModelFormat) *GenRetopologyOptions {
	o.OutputModelFormat = format
	return o
}

// SetFaceType sets the face type
func (o *GenRetopologyOptions) SetFaceType(faceType FaceType) *GenRetopologyOptions {
	o.FaceType = faceType
	return o
}

// SetDetailLevel sets the detail level for Hunyuan models
func (o *GenRetopologyOptions) SetDetailLevel(level DetailLevel) *GenRetopologyOptions {
	o.DetailLevel = &level
	return o
}

// SetFaceNum sets the target face count for VISVISE models
func (o *GenRetopologyOptions) SetFaceNum(faceNum int) *GenRetopologyOptions {
	o.FaceNum = &faceNum
	return o
}

// SetSmoothStrength sets the smoothing strength (0.0 no smoothing / 1.0 full smoothing)
func (o *GenRetopologyOptions) SetSmoothStrength(strength float64) *GenRetopologyOptions {
	o.SmoothStrength = &strength
	return o
}

// SetParentModelID sets the parent model ID.
// For the two-stage VISVISE (VV) retopology it points to the first-stage
// 「重拓扑-连通体」asset (node_type=19).
func (o *GenRetopologyOptions) SetParentModelID(modelID string) *GenRetopologyOptions {
	o.ParentModelID = modelID
	return o
}

// SetDisableNormalization sets whether to disable normalization of the output model (default false)
func (o *GenRetopologyOptions) SetDisableNormalization(disable bool) *GenRetopologyOptions {
	o.DisableNormalization = &disable
	return o
}

// GenRTPConnectedOptions defines optional parameters for GenRTPConnected (重拓扑-连通体, node_type=19)
type GenRTPConnectedOptions struct {
	Name           string // optional, task name (auto-generated if empty)
	AlgorithmModel string // optional, algorithm model name; auto-selected if empty
}

// NewGenRTPConnectedOptions creates GenRTPConnectedOptions with common defaults
func NewGenRTPConnectedOptions() *GenRTPConnectedOptions {
	return &GenRTPConnectedOptions{
		Name: "gen_rtp_connected",
	}
}

// SetName sets the task name
func (o *GenRTPConnectedOptions) SetName(name string) *GenRTPConnectedOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenRTPConnectedOptions) SetAlgorithmModel(model string) *GenRTPConnectedOptions {
	o.AlgorithmModel = model
	return o
}

// GenLODOptions defines optional parameters for GenLOD
type GenLODOptions struct {
	Name              string            // optional, task name (auto-generated if empty)
	AlgorithmModel    string            // optional, algorithm model name
	OutputModelFormat OutputModelFormat // optional, output format (default fbx)
	GenTimes          int               // optional, number of generations (default 3)
	EnableQC          bool              // optional, enable LOD quality check and pick the best candidate
}

// NewGenLODOptions creates GenLODOptions with common defaults
func NewGenLODOptions() *GenLODOptions {
	return &GenLODOptions{
		Name:              "gen_lod",
		OutputModelFormat: OutputModelFormatFBX,
		GenTimes:          3,
	}
}

// SetName sets the task name
func (o *GenLODOptions) SetName(name string) *GenLODOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenLODOptions) SetAlgorithmModel(model string) *GenLODOptions {
	o.AlgorithmModel = model
	return o
}

// SetOutputModelFormat sets the output model format
func (o *GenLODOptions) SetOutputModelFormat(format OutputModelFormat) *GenLODOptions {
	o.OutputModelFormat = format
	return o
}

// SetGenTimes sets the number of generations
func (o *GenLODOptions) SetGenTimes(times int) *GenLODOptions {
	o.GenTimes = times
	return o
}

// SetEnableQC sets whether to enable LOD quality check (pick the best candidate)
func (o *GenLODOptions) SetEnableQC(enable bool) *GenLODOptions {
	o.EnableQC = enable
	return o
}

// GenUVOptions defines optional parameters for GenUV
type GenUVOptions struct {
	Name                string            // optional, task name (auto-generated if empty)
	AlgorithmModel      string            // optional, algorithm model name
	EnableAutoSmoothing *bool             // optional, enable auto-smoothing
	OutputModelFormat   OutputModelFormat // optional, output format (default fbx)
	LightmapResolution  *int              // optional, lightmap resolution (default 1024)
	UvIslandPadding     *int              // optional, uv island padding (default 16)
	PackIntoSameUvSpace *bool             // optional, pack into same uv space
	UvOverlap           *bool             // optional, uv overlap
}

// NewGenUVOptions creates GenUVOptions with common defaults
func NewGenUVOptions() *GenUVOptions {
	return &GenUVOptions{
		Name: "gen_uv",
	}
}

// SetName sets the task name
func (o *GenUVOptions) SetName(name string) *GenUVOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenUVOptions) SetAlgorithmModel(model string) *GenUVOptions {
	o.AlgorithmModel = model
	return o
}

// SetEnableAutoSmoothing enables auto-smoothing
func (o *GenUVOptions) SetEnableAutoSmoothing(enable bool) *GenUVOptions {
	o.EnableAutoSmoothing = &enable
	return o
}

// SetOutputModelFormat sets the output model format
func (o *GenUVOptions) SetOutputModelFormat(format OutputModelFormat) *GenUVOptions {
	o.OutputModelFormat = format
	return o
}

// SetLightmapResolution sets the lightmap resolution (default 1024)
func (o *GenUVOptions) SetLightmapResolution(resolution int) *GenUVOptions {
	o.LightmapResolution = &resolution
	return o
}

// SetUvIslandPadding sets the UV island padding (default 16)
func (o *GenUVOptions) SetUvIslandPadding(padding int) *GenUVOptions {
	o.UvIslandPadding = &padding
	return o
}

// SetPackIntoSameUvSpace sets whether to pack all UV islands into the same UV space
func (o *GenUVOptions) SetPackIntoSameUvSpace(pack bool) *GenUVOptions {
	o.PackIntoSameUvSpace = &pack
	return o
}

// SetUvOverlap sets whether to allow UV overlap
func (o *GenUVOptions) SetUvOverlap(overlap bool) *GenUVOptions {
	o.UvOverlap = &overlap
	return o
}

// GenTextureOptions defines optional parameters for GenTexture
type GenTextureOptions struct {
	Name           string // optional, task name (auto-generated if empty)
	AlgorithmModel string // optional, algorithm model name
	InputView      *View  // optional, reference view (required with prompt)
	Resolution     *int   // optional, resolution (e.g. 1024, 2048)
	UnwarpUV       *bool  // optional, also unwrap UV
	Prompt         string // optional, text prompt for texture
}

// NewGenTextureOptions creates GenTextureOptions with common defaults
func NewGenTextureOptions() *GenTextureOptions {
	return &GenTextureOptions{
		Name: "gen_texture",
	}
}

// SetName sets the task name
func (o *GenTextureOptions) SetName(name string) *GenTextureOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenTextureOptions) SetAlgorithmModel(model string) *GenTextureOptions {
	o.AlgorithmModel = model
	return o
}

// SetInputView sets the reference view
func (o *GenTextureOptions) SetInputView(view *View) *GenTextureOptions {
	o.InputView = view
	return o
}

// SetResolution sets the texture resolution
func (o *GenTextureOptions) SetResolution(res int) *GenTextureOptions {
	o.Resolution = &res
	return o
}

// SetUnwarpUV enables UV unwrapping
func (o *GenTextureOptions) SetUnwarpUV(unwarp bool) *GenTextureOptions {
	o.UnwarpUV = &unwarp
	return o
}

// SetPrompt sets the text prompt
func (o *GenTextureOptions) SetPrompt(prompt string) *GenTextureOptions {
	o.Prompt = prompt
	return o
}

// GenRiggingOptions defines optional parameters for GenRigging
type GenRiggingOptions struct {
	Name               string               // optional, task name (auto-generated if empty)
	AlgorithmModel     string               // optional, algorithm model name
	MeshCategory       MeshCategory         // optional, MeshCategoryHumanoid (default) or MeshCategoryTetrapod
	TemplateSkeleton   FileInput            // optional, template skeleton
	MeshNames          []string             // optional, meshes
	AlgoScenario       *RiggingAlgoScenario // optional, algo scenario
	GenerateRoot       bool                 // optional, generate root
	Temperature        float64              // optional, temperature
	NumBeams           int                  // optional, number of beams
	EnableAutoSkinning *bool                // optional, enable one-click skeleton + skinning (algo_scenario=4)
}

// NewGenRiggingOptions creates GenRiggingOptions with common defaults
func NewGenRiggingOptions() *GenRiggingOptions {
	return &GenRiggingOptions{
		Name:         "gen_rigging",
		MeshCategory: MeshCategoryHumanoid,
		Temperature:  -1,
		NumBeams:     -1,
	}
}

// SetName sets the task name
func (o *GenRiggingOptions) SetName(name string) *GenRiggingOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenRiggingOptions) SetAlgorithmModel(model string) *GenRiggingOptions {
	o.AlgorithmModel = model
	return o
}

// SetMeshCategory sets the mesh category
func (o *GenRiggingOptions) SetMeshCategory(category MeshCategory) *GenRiggingOptions {
	o.MeshCategory = category
	return o
}

// SetTemplateSkeleton sets the template skeleton
func (o *GenRiggingOptions) SetTemplateSkeleton(skeleton FileInput) *GenRiggingOptions {
	o.TemplateSkeleton = skeleton
	return o
}

// SetMeshNames sets the mesh names
func (o *GenRiggingOptions) SetMeshNames(names []string) *GenRiggingOptions {
	o.MeshNames = names
	return o
}

// SetAlgoScenario sets the algo scenario
func (o *GenRiggingOptions) SetAlgoScenario(scenario RiggingAlgoScenario) *GenRiggingOptions {
	o.AlgoScenario = &scenario
	return o
}

// SetGenerateRoot sets whether to generate root skeleton
func (o *GenRiggingOptions) SetGenerateRoot(generate bool) *GenRiggingOptions {
	o.GenerateRoot = generate
	return o
}

// SetTemperature sets the temperature
func (o *GenRiggingOptions) SetTemperature(temp float64) *GenRiggingOptions {
	o.Temperature = temp
	return o
}

// SetNumBeams sets the number of beams
func (o *GenRiggingOptions) SetNumBeams(beams int) *GenRiggingOptions {
	o.NumBeams = beams
	return o
}

// SetEnableAutoSkinning enables one-click skeleton + skinning (algo_scenario=4)
func (o *GenRiggingOptions) SetEnableAutoSkinning(enable bool) *GenRiggingOptions {
	o.EnableAutoSkinning = &enable
	return o
}

// GenSkinningOptions defines optional parameters for GenSkinning
type GenSkinningOptions struct {
	Name           string   // optional, task name (auto-generated if empty)
	AlgorithmModel string   // optional, algorithm model name
	MeshNames      []string // required, meshes to skin
	JointNames     []string // required, joints to skin
}

// NewGenSkinningOptions creates GenSkinningOptions
func NewGenSkinningOptions(meshNames, jointNames []string) *GenSkinningOptions {
	return &GenSkinningOptions{
		Name:       "gen_skinning",
		MeshNames:  meshNames,
		JointNames: jointNames,
	}
}

// SetName sets the task name
func (o *GenSkinningOptions) SetName(name string) *GenSkinningOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenSkinningOptions) SetAlgorithmModel(model string) *GenSkinningOptions {
	o.AlgorithmModel = model
	return o
}

// SetMeshNames sets the mesh names to skin
func (o *GenSkinningOptions) SetMeshNames(names []string) *GenSkinningOptions {
	o.MeshNames = names
	return o
}

// SetJointNames sets the joint names to skin
func (o *GenSkinningOptions) SetJointNames(names []string) *GenSkinningOptions {
	o.JointNames = names
	return o
}

// GenVideoMotionOptions defines optional parameters for GenVideoMotion
type GenVideoMotionOptions struct {
	Name              string            // optional, task name (auto-generated if empty)
	AlgorithmModel    string            // optional, algorithm model name
	OutputModelFormat OutputModelFormat // optional, output format (default fbx)
	WithHand          *bool             // optional, enable hand capture
	MultipleTrack     *bool             // optional, enable multi-person capture
	RotateAxisAngle   []float64         // optional, rotation axis-angle [x, y, z] (radians)
}

// NewGenVideoMotionOptions creates GenVideoMotionOptions with common defaults
func NewGenVideoMotionOptions() *GenVideoMotionOptions {
	return &GenVideoMotionOptions{
		Name:              "gen_video_motion",
		OutputModelFormat: OutputModelFormatFBX,
	}
}

// SetName sets the task name
func (o *GenVideoMotionOptions) SetName(name string) *GenVideoMotionOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenVideoMotionOptions) SetAlgorithmModel(model string) *GenVideoMotionOptions {
	o.AlgorithmModel = model
	return o
}

// SetOutputModelFormat sets the output model format
func (o *GenVideoMotionOptions) SetOutputModelFormat(format OutputModelFormat) *GenVideoMotionOptions {
	o.OutputModelFormat = format
	return o
}

// SetWithHand enables hand capture
func (o *GenVideoMotionOptions) SetWithHand(enable bool) *GenVideoMotionOptions {
	o.WithHand = &enable
	return o
}

// SetMultipleTrack enables multi-person capture
func (o *GenVideoMotionOptions) SetMultipleTrack(enable bool) *GenVideoMotionOptions {
	o.MultipleTrack = &enable
	return o
}

// SetRotateAxisAngle sets the rotation axis-angle
func (o *GenVideoMotionOptions) SetRotateAxisAngle(x, y, z float64) *GenVideoMotionOptions {
	o.RotateAxisAngle = []float64{x, y, z}
	return o
}

// GenTextMotionOptions defines optional parameters for GenTextMotion
type GenTextMotionOptions struct {
	Name              string            // optional, task name (auto-generated if empty)
	AlgorithmModel    string            // optional, algorithm model name
	OutputModelFormat OutputModelFormat // optional, output format (default fbx)
	Segments          []MotionSegment   // optional, multi-segment timeline (takes priority over prompt)
	Prompt            string            // optional, single-segment prompt (ignored when segments is non-empty)
	EnableRewrite     *bool             // optional, enable rewrite option (default true)
	Duration          *int              // optional, animation duration in seconds (single-segment prompt mode only)
	EnableLoop        *bool             // optional, enable loop playback
	LoopFrames        *int              // optional, loop frames (1~20)
	// RootPositionHardConstraint 文生动画：位置控制点是否开启硬约束
	RootPositionHardConstraint *bool
	// RootHeadingHardConstraint 文生动画：朝向控制点是否开启硬约束
	RootHeadingHardConstraint *bool
	// KeyframeHardConstraint 文生动画：姿态控制点是否开启硬约束
	KeyframeHardConstraint *bool
	// PoseModelURL 文生动画：pose控制轨道中所有帧的pose按顺序排列在时间轴上的fbx文件链接，
	// 支持本地路径 / bytes / io.Reader / VISVISE 平台 COS URL，本地文件自动上传
	PoseModelURL FileInput
}

// NewGenTextMotionOptions creates GenTextMotionOptions with common defaults
func NewGenTextMotionOptions() *GenTextMotionOptions {
	return &GenTextMotionOptions{
		Name:              "gen_text_motion",
		OutputModelFormat: OutputModelFormatFBX,
	}
}

// SetName sets the task name
func (o *GenTextMotionOptions) SetName(name string) *GenTextMotionOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenTextMotionOptions) SetAlgorithmModel(model string) *GenTextMotionOptions {
	o.AlgorithmModel = model
	return o
}

// SetOutputModelFormat sets the output model format
func (o *GenTextMotionOptions) SetOutputModelFormat(format OutputModelFormat) *GenTextMotionOptions {
	o.OutputModelFormat = format
	return o
}

// SetSegments sets the multi-segment timeline. Non-empty segments take
// priority over the single prompt.
func (o *GenTextMotionOptions) SetSegments(segments []MotionSegment) *GenTextMotionOptions {
	o.Segments = segments
	return o
}

// SetPrompt sets the single-segment prompt (ignored when segments is non-empty)
func (o *GenTextMotionOptions) SetPrompt(prompt string) *GenTextMotionOptions {
	o.Prompt = prompt
	return o
}

// SetEnableRewrite sets whether to enable the rewrite option
func (o *GenTextMotionOptions) SetEnableRewrite(enable bool) *GenTextMotionOptions {
	o.EnableRewrite = &enable
	return o
}

// SetDuration sets the animation duration in seconds (single-segment prompt mode only)
func (o *GenTextMotionOptions) SetDuration(duration int) *GenTextMotionOptions {
	o.Duration = &duration
	return o
}

// SetEnableLoop sets whether to enable loop playback
func (o *GenTextMotionOptions) SetEnableLoop(enable bool) *GenTextMotionOptions {
	o.EnableLoop = &enable
	return o
}

// SetLoopFrames sets the loop frames (1~20)
func (o *GenTextMotionOptions) SetLoopFrames(loopFrames int) *GenTextMotionOptions {
	o.LoopFrames = &loopFrames
	return o
}

// SetRootPositionHardConstraint sets whether the displacement control points are hard constraints
func (o *GenTextMotionOptions) SetRootPositionHardConstraint(enable bool) *GenTextMotionOptions {
	o.RootPositionHardConstraint = &enable
	return o
}

// SetRootHeadingHardConstraint sets whether the heading control points are hard constraints
func (o *GenTextMotionOptions) SetRootHeadingHardConstraint(enable bool) *GenTextMotionOptions {
	o.RootHeadingHardConstraint = &enable
	return o
}

// SetKeyframeHardConstraint sets whether the pose (keyframe) control points are hard constraints
func (o *GenTextMotionOptions) SetKeyframeHardConstraint(enable bool) *GenTextMotionOptions {
	o.KeyframeHardConstraint = &enable
	return o
}

// SetPoseModelURL sets the fbx file that holds the pose track of all frames on the timeline.
// Accepts a local file path (uploaded automatically), bytes / io.Reader,
// or an already uploaded VISVISE platform COS URL.
func (o *GenTextMotionOptions) SetPoseModelURL(poseModel FileInput) *GenTextMotionOptions {
	o.PoseModelURL = poseModel
	return o
}

// GenPoseOptions defines optional parameters for GenPose
type GenPoseOptions struct {
	Name              string            // optional, task name (auto-generated if empty)
	AlgorithmModel    string            // optional, algorithm model name
	OutputModelFormat OutputModelFormat // optional, output format (default fbx)
}

// NewGenPoseOptions creates GenPoseOptions with common defaults
func NewGenPoseOptions() *GenPoseOptions {
	return &GenPoseOptions{
		Name:              "gen_pose",
		OutputModelFormat: OutputModelFormatFBX,
	}
}

// SetName sets the task name
func (o *GenPoseOptions) SetName(name string) *GenPoseOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenPoseOptions) SetAlgorithmModel(model string) *GenPoseOptions {
	o.AlgorithmModel = model
	return o
}

// SetOutputModelFormat sets the output model format
func (o *GenPoseOptions) SetOutputModelFormat(format OutputModelFormat) *GenPoseOptions {
	o.OutputModelFormat = format
	return o
}

// GenSegment2DOptions defines optional parameters for GenSegment2D
type GenSegment2DOptions struct {
	Name              string            // optional, task name (auto-generated if empty)
	AlgorithmModel    string            // optional, algorithm model name
	InputView         *View             // optional, input view (with model_id_360)
	SplitType         *SegmentSplitType // optional, split type
	Skip360Preprocess *bool             // optional, skip 360 preprocess (default false)
	// SkipRemoveBackground 是否跳过去背景预处理（默认 false，即跳过 360 时默认去背景）。
	// 仅在 Skip360Preprocess=true 时生效：为 true 时原始输入图直接送拆分算法
	SkipRemoveBackground *bool
	// DecompositionPlan 拆解 plan（json 文件）。支持本地文件路径（SDK 自动上传 COS）、
	// bytes / io.Reader，或已上传的 VISVISE 平台 COS URL；为空时不下发给算法
	DecompositionPlan FileInput
	OnThinking        ThinkingCallback // optional, callback for thinking events
	ReadTimeout       int
}

// NewGenSegment2DOptions creates GenSegment2DOptions with common defaults
func NewGenSegment2DOptions() *GenSegment2DOptions {
	return &GenSegment2DOptions{
		Name: "gen_segment_2d",
	}
}

// SetName sets the task name
func (o *GenSegment2DOptions) SetName(name string) *GenSegment2DOptions {
	o.Name = name
	return o
}

// SetAlgorithmModel sets the algorithm model
func (o *GenSegment2DOptions) SetAlgorithmModel(model string) *GenSegment2DOptions {
	o.AlgorithmModel = model
	return o
}

// SetInputView sets the input view
func (o *GenSegment2DOptions) SetInputView(view *View) *GenSegment2DOptions {
	o.InputView = view
	return o
}

// SetSplitType sets the split type
func (o *GenSegment2DOptions) SetSplitType(splitType SegmentSplitType) *GenSegment2DOptions {
	o.SplitType = &splitType
	return o
}

// SetSkip360Preprocess sets whether to skip the 360 preprocess
func (o *GenSegment2DOptions) SetSkip360Preprocess(skip bool) *GenSegment2DOptions {
	o.Skip360Preprocess = &skip
	return o
}

// SetSkipRemoveBackground sets whether to skip the background removal preprocess.
// Only takes effect when Skip360Preprocess is true; when true, the raw input images
// are sent to the segmentation algorithm without background removal.
func (o *GenSegment2DOptions) SetSkipRemoveBackground(skip bool) *GenSegment2DOptions {
	o.SkipRemoveBackground = &skip
	return o
}

// SetDecompositionPlan sets the decomposition plan (a json file).
// Accepts a local file path (uploaded automatically), bytes / io.Reader,
// or an already uploaded VISVISE platform COS URL.
// When empty, the field is not sent and the algorithm infers the plan itself.
func (o *GenSegment2DOptions) SetDecompositionPlan(plan FileInput) *GenSegment2DOptions {
	o.DecompositionPlan = plan
	return o
}

// SetOnThinking sets the thinking callback
func (o *GenSegment2DOptions) SetOnThinking(callback ThinkingCallback) *GenSegment2DOptions {
	o.OnThinking = callback
	return o
}

// SetReadTimeout sets the readTimeout
func (o *GenSegment2DOptions) SetReadTimeout(readTimeout int) *GenSegment2DOptions {
	o.ReadTimeout = readTimeout
	return o
}

// ══════════════════════════════════════════════════════════════════════════════
// ImageCutout Options
// ══════════════════════════════════════════════════════════════════════════════

// ImageCutoutOptions 定义抠图（image_cutout）的区域配置。
// 两套结构彼此独立：一次请求只能使用其中一种（Boxes 与 Polygons 不能同时传入），
// 仅在 mode=ImageCutoutModeBox 时需要指定；参数合法性由服务端校验。
type ImageCutoutOptions struct {
	// Boxes 按框抠图配置列表（每个元素对应一张图片）
	Boxes []ImageCutoutBoxGroup
	// Polygons 按多边形抠图配置列表（每个元素对应一张图片）
	Polygons []ImageCutoutPolygonGroup
}

// NewImageCutoutOptions 创建 ImageCutoutOptions（默认不带区域配置）
func NewImageCutoutOptions() *ImageCutoutOptions {
	return &ImageCutoutOptions{}
}

// SetBoxes 设置按框抠图配置（与 Polygons 互斥）
func (o *ImageCutoutOptions) SetBoxes(boxes []ImageCutoutBoxGroup) *ImageCutoutOptions {
	o.Boxes = boxes
	return o
}

// SetPolygons 设置按多边形抠图配置（与 Boxes 互斥）
func (o *ImageCutoutOptions) SetPolygons(polygons []ImageCutoutPolygonGroup) *ImageCutoutOptions {
	o.Polygons = polygons
	return o
}

// ══════════════════════════════════════════════════════════════════════════════
// Client Options
// ══════════════════════════════════════════════════════════════════════════════

// ClientOptions defines optional parameters for creating a Client.
// Use NewClientOptions() to create with default values, then chain setters.
type ClientOptions struct {
	Env     Environment // optional, environment (default EnvProd)
	Timeout int         // optional, HTTP timeout in seconds (default 30)
	Debug   bool        // optional, enable debug logging (default false)
}

// NewClientOptions creates ClientOptions with default values.
// Defaults: Env=EnvProd, Timeout=30, Debug=false.
//
// 示例:
//
//	opts := visvise.NewClientOptions().SetEnv(visvise.EnvDev).SetDebug(true)
//	client := visvise.NewClient("app_id", "secret_key", opts)
func NewClientOptions() *ClientOptions {
	return &ClientOptions{
		Env:     EnvProd,
		Timeout: 30,
		Debug:   false,
	}
}

// SetEnv sets the environment
func (o *ClientOptions) SetEnv(env Environment) *ClientOptions {
	o.Env = env
	return o
}

// SetTimeout sets the HTTP timeout in seconds
func (o *ClientOptions) SetTimeout(seconds int) *ClientOptions {
	o.Timeout = seconds
	return o
}

// SetDebug enables debug logging
func (o *ClientOptions) SetDebug(enabled bool) *ClientOptions {
	o.Debug = enabled
	return o
}
