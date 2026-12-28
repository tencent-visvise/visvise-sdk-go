package visvise

import (
	"encoding/json"
	"time"
)

// View represents the multi-view structure
type View struct {
	MainView   string `json:"main_view"`
	BackView   string `json:"back_view,omitempty"`
	LeftView   string `json:"left_view,omitempty"`
	RightView  string `json:"right_view,omitempty"`
	TopView    string `json:"top_view,omitempty"`
	BottomView string `json:"bottom_view,omitempty"`
	// 以下三个视图目前仅图生3D（中模，node_type=11）会透传给算法
	FrontView      string `json:"front_view,omitempty"`
	FrontLeftView  string `json:"front_left_view,omitempty"`
	FrontRightView string `json:"front_right_view,omitempty"`
}

// ToMap converts View to map
func (v *View) ToMap() map[string]interface{} {
	m := map[string]interface{}{"main_view": v.MainView}
	if v.BackView != "" {
		m["back_view"] = v.BackView
	}
	if v.LeftView != "" {
		m["left_view"] = v.LeftView
	}
	if v.RightView != "" {
		m["right_view"] = v.RightView
	}
	if v.TopView != "" {
		m["top_view"] = v.TopView
	}
	if v.BottomView != "" {
		m["bottom_view"] = v.BottomView
	}
	if v.FrontView != "" {
		m["front_view"] = v.FrontView
	}
	if v.FrontLeftView != "" {
		m["front_left_view"] = v.FrontLeftView
	}
	if v.FrontRightView != "" {
		m["front_right_view"] = v.FrontRightView
	}
	return m
}

// ImageGen360ExtraReference 图生360 - 参考图。
// Path 支持本地路径 / VISVISE 平台 COS URL / 二进制内容，Gen360 会自动上传到当前账号的 COS 目录。
type ImageGen360ExtraReference struct {
	Path   FileInput `json:"path"`             // 参考图，Gen360 自动上传
	Prompt string    `json:"prompt,omitempty"` // 参考图说明
}

// ImageGen360RevisionViews 图生360 续改参数中的视图。
// 各视图支持本地路径 / VISVISE 平台 COS URL / 二进制内容，Gen360 会自动上传到当前账号的 COS 目录。
type ImageGen360RevisionViews struct {
	MainView       FileInput `json:"main_view,omitempty"`
	BackView       FileInput `json:"back_view,omitempty"`
	LeftView       FileInput `json:"left_view,omitempty"`
	RightView      FileInput `json:"right_view,omitempty"`
	TopView        FileInput `json:"top_view,omitempty"`
	BottomView     FileInput `json:"bottom_view,omitempty"`
	FrontView      FileInput `json:"front_view,omitempty"`
	FrontLeftView  FileInput `json:"front_left_view,omitempty"`
	FrontRightView FileInput `json:"front_right_view,omitempty"`
}

// ImageGen360Revision 图生360 - 续改参数。
// Caption 为上一次返回的 caption 全文（原样回传），Prompt 为本次修改指令。
type ImageGen360Revision struct {
	Caption string                    `json:"caption,omitempty"`
	Prompt  string                    `json:"prompt,omitempty"`
	Views   *ImageGen360RevisionViews `json:"views,omitempty"`
}

// SaveRTPConnectedResult represents the save_rtp_connected API response
type SaveRTPConnectedResult struct {
	// ModelID 新创建的 rtp-连通体资产 ID（node_type=19，status=3），
	// 作为第二段「重拓扑」（node_type=1）的 parent_model_id 使用
	ModelID string `json:"model_id"`
}

// Gen3DModelRequest 生成3D模型资产（gen_3d_model）的请求参数
type Gen3DModelRequest struct {
	// Name 模型资产名称（必选）
	Name string
	// NodeType 节点类型（必选）
	NodeType int
	// Params 生成参数（必选），按节点类型填对应的子参数
	Params map[string]interface{}
	// ParentModelID 父模型资产 ID（可选），两段式重拓扑时指向 node_type=19 资产
	ParentModelID string
	// InputView 输入视图（可选）
	InputView *View
	// InputModel 输入模型 COS 地址（zip，可选）
	InputModel string
	// InputModelFormat 输入模型格式 fbx/obj/glb（可选）
	InputModelFormat string
	// InputVideo 输入视频 COS 地址（可选）
	InputVideo string
}

// SegmentParams 2D 拆分的可选参数：跳过 360 前置 + 算法可控参数。
// 全部字段为指针 / 空值表示「不传」，由后端按默认值补齐。
type SegmentParams struct {
	Skip360Preprocess *bool // 是否跳过图生360前置处理（默认 false）
	// SkipRemoveBackground 是否跳过去背景预处理（默认 false，即跳过 360 时默认去背景）。
	// 仅在 Skip360Preprocess=true 时生效：为 true 时原始输入图直接送拆分算法
	SkipRemoveBackground *bool
	// DecompositionPlan 拆解 plan 的 COS 路径，为空时不下发给算法
	DecompositionPlan string
}

// ToMap converts SegmentParams to map（只包含显式传入的字段）
func (p *SegmentParams) ToMap() map[string]interface{} {
	if p == nil {
		return nil
	}
	m := map[string]interface{}{}
	if p.Skip360Preprocess != nil {
		m["skip_360_preprocess"] = *p.Skip360Preprocess
	}
	if p.SkipRemoveBackground != nil {
		m["skip_remove_background"] = *p.SkipRemoveBackground
	}
	if p.DecompositionPlan != "" {
		m["decomposition_plan"] = p.DecompositionPlan
	}
	return m
}

// Pixel represents a pixel coordinate (2D split re-edit)
type Pixel struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Rect represents a rectangle selection (2D split re-edit)
type Rect struct {
	LeftTopPixel     *Pixel `json:"left_top_pixel"`
	RightBottomPixel *Pixel `json:"right_bottom_pixel"`
}

// SegmentComponent represents a single segmented component (2D split)
type SegmentComponent struct {
	Label int    `json:"label"`
	Color string `json:"color"`
	Name  string `json:"name"`
}

// SegmentData represents the segmentation result data (2D split)
type SegmentData struct {
	Components    []SegmentComponent `json:"components"`
	MaskImage     string             `json:"mask_image,omitempty"`
	Shape         []int              `json:"shape,omitempty"`
	DataPath      string             `json:"data_path,omitempty"`
	MaskImagePath string             `json:"mask_image_path,omitempty"`
}

// OperatorResult represents a single-view operation result (2D split re-edit)
type OperatorResult struct {
	ClientID     string       `json:"client_id"`
	SegmentData  *SegmentData `json:"segment_data,omitempty"`
	EnableRevoke bool         `json:"enable_revoke"`
	EnableRedo   bool         `json:"enable_redo"`
	OriginView   *View        `json:"origin_view,omitempty"`
}

// MultiViewSegmentResult represents the multi-view result (2D split re-edit)
type MultiViewSegmentResult struct {
	MainViewData  *OperatorResult `json:"main_view_data,omitempty"`
	LeftViewData  *OperatorResult `json:"left_view_data,omitempty"`
	RightViewData *OperatorResult `json:"right_view_data,omitempty"`
	BackViewData  *OperatorResult `json:"back_view_data,omitempty"`
	ClientID      string          `json:"client_id,omitempty"`
	OriginView    *View           `json:"origin_view,omitempty"`
}

// SegmentViewData 资产详情中单个视图的分割数据。
// 字段与二次编辑返回的 SegmentData 完全一致，此处直接复用，避免重复定义。
type SegmentViewData = SegmentData

// SegmentColorImgs 各视图彩色预览图（COS 预签名 URL，24h 有效）
type SegmentColorImgs struct {
	MainView   string `json:"main_view,omitempty"`
	BackView   string `json:"back_view,omitempty"`
	LeftView   string `json:"left_view,omitempty"`
	RightView  string `json:"right_view,omitempty"`
	TopView    string `json:"top_view,omitempty"`
	BottomView string `json:"bottom_view,omitempty"`
}

// SegmentOutput 2D 拆分产物，仅 node_type=14（2D 拆分）的资产有值。
// 各视图按实际参与拆分的情况填充：正视图必有；顶/底仅在 skip_360_preprocess=true
// 且传入了对应视图时才有值。
type SegmentOutput struct {
	MainView   *SegmentViewData  `json:"main_view,omitempty"`
	LeftView   *SegmentViewData  `json:"left_view,omitempty"`
	RightView  *SegmentViewData  `json:"right_view,omitempty"`
	BackView   *SegmentViewData  `json:"back_view,omitempty"`
	TopView    *SegmentViewData  `json:"top_view,omitempty"`
	BottomView *SegmentViewData  `json:"bottom_view,omitempty"`
	OriginView *View             `json:"origin_view,omitempty"` // 送算法的原始视图
	ColorImgs  *SegmentColorImgs `json:"color_imgs,omitempty"`
	ZipPath    string            `json:"zip_path,omitempty"` // 算法拆分产物 zip（预签名，24h 有效）
}

// decodeData re-marshals an already-decoded JSON value into the target struct.
func decodeData(data interface{}, v interface{}) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// StyleParam represents a stylized image result used to create a 2D preprocess asset.
type StyleParam struct {
	StyleType   StyleType `json:"style_type"`
	ResultImage string    `json:"result_image"`
}

// RemovePatternParam represents a pattern-removed image result used to create a 2D preprocess asset.
type RemovePatternParam struct {
	ResultImage string `json:"result_image"`
}

// ReduceFace represents the LOD single level reduce face configuration
type ReduceFace struct {
	ReduceLevel   int      `json:"reduce_level"`
	ReducePercent int      `json:"reduce_percent"`
	FaceType      FaceType `json:"face_type"` // 1: Triangle, 2: Quad
	FaceNum       int      `json:"face_num,omitempty"`
	FaceTab       int      `json:"face_tab,omitempty"`
}

// ToMap converts ReduceFace to map, omitting empty optional fields
func (r *ReduceFace) ToMap() map[string]interface{} {
	m := map[string]interface{}{
		"reduce_level":   r.ReduceLevel,
		"reduce_percent": r.ReducePercent,
		"face_type":      r.FaceType,
	}
	if r.FaceNum != 0 {
		m["face_num"] = r.FaceNum
	}
	if r.FaceTab != 0 {
		m["face_tab"] = r.FaceTab
	}
	return m
}

// MotionSegment represents a single segment in a text-to-motion timeline.
// It mirrors the backend MotionSegment protocol. The index field is
// server-internal (generated by the server in array order) and is not exposed
// by the SDK.
type MotionSegment struct {
	Text                    string             // required, segment action description
	NumFrames               *int               // optional, segment frame count
	Duration                *float64           // optional, segment duration in seconds
	OverlapFramesWithPrev   *int               // optional, transition frames with the previous segment
	OverlapDurationWithPrev *float64           // optional, transition duration (s) with the previous segment
	Constraints             *MotionConstraints // optional, segment motion constraints (text-to-motion 1.5 only)
}

// ToMap converts MotionSegment to a map, omitting nil optional fields.
func (s *MotionSegment) ToMap() map[string]interface{} {
	m := map[string]interface{}{"text": s.Text}
	if s.NumFrames != nil {
		m["num_frames"] = *s.NumFrames
	}
	if s.Duration != nil {
		m["duration"] = *s.Duration
	}
	if s.OverlapFramesWithPrev != nil {
		m["overlap_frames_with_prev"] = *s.OverlapFramesWithPrev
	}
	if s.OverlapDurationWithPrev != nil {
		m["overlap_duration_with_prev"] = *s.OverlapDurationWithPrev
	}
	if s.Constraints != nil {
		m["constraints"] = s.Constraints.ToMap()
	}
	return m
}

// MotionConstraints represents the motion constraints of a single segment
// (displacement / heading / pose control points), used by text-to-motion 1.5.
type MotionConstraints struct {
	// Points 该段位移控制点
	Points []MotionConstraintPoint `json:"points,omitempty"`
	// Headings 该段朝向控制点
	Headings []MotionConstraintHeading `json:"headings,omitempty"`
	// Poses 该段 pose 约束点
	Poses []MotionConstraintPose `json:"poses,omitempty"`
}

// ToMap converts MotionConstraints to a map, omitting empty control point lists.
func (c *MotionConstraints) ToMap() map[string]interface{} {
	m := map[string]interface{}{}
	if len(c.Points) > 0 {
		m["points"] = c.Points
	}
	if len(c.Headings) > 0 {
		m["headings"] = c.Headings
	}
	if len(c.Poses) > 0 {
		m["poses"] = c.Poses
	}
	return m
}

// MotionConstraintPoint represents a displacement control point of a segment.
// frame and duration cannot both be empty; frame takes precedence when both are set.
type MotionConstraintPoint struct {
	// Frame 帧号，须小于该段的 num_frames
	Frame *int `json:"frame,omitempty"`
	// Duration 时长(s)，须小于该段的 duration
	Duration *float64 `json:"duration,omitempty"`
	// X X 位移
	X float64 `json:"x"`
	// Z Z 位移
	Z float64 `json:"z"`
}

// MotionConstraintHeading represents a heading control point of a segment.
// frame and duration cannot both be empty; frame takes precedence when both are set.
type MotionConstraintHeading struct {
	// Frame 帧号，须小于该段的 num_frames
	Frame *int `json:"frame,omitempty"`
	// Duration 时长(s)，须小于该段的 duration
	Duration *float64 `json:"duration,omitempty"`
	// Yaw 朝向角(度)，0 指向 Z+，转向 X+ 为正，可为负，-180 与 180 等价
	Yaw float64 `json:"yaw"`
}

// MotionConstraintPose represents a pose control point of a segment.
// The pose comes from the frame at pose_idx of the pose_model_url file.
type MotionConstraintPose struct {
	// Frame 帧号，须小于该段的 num_frames
	Frame *int `json:"frame,omitempty"`
	// Duration 时长(s)，须小于该段的 duration
	Duration *float64 `json:"duration,omitempty"`
	// PoseIdx 使用的 pose 来自 pose_model_url 文件中的第 pose_idx 帧
	PoseIdx int `json:"pose_idx"`
}

// Sorter represents a sort rule for the model list query
type Sorter struct {
	Name  string `json:"name"`  // 排序字段 (e.g. create_time)
	Order string `json:"order"` // 排序顺序 (asc/desc)
}

// CosCred represents the COS temporary credentials
type CosCred struct {
	TmpSecretID  string `json:"tmp_secret_id"`
	TmpSecretKey string `json:"tmp_secret_key"`
	SessionToken string `json:"session_token"`
}

// GetCosCredResult represents the get_cos_cred API response
type GetCosCredResult struct {
	Cred        CosCred `json:"cred"`
	StartTime   int64   `json:"start_time"`
	ExpiredTime int64   `json:"expired_time"`
	Bucket      string  `json:"bucket"`
	Region      string  `json:"region"`
	PathPrefix  string  `json:"path_prefix"`
}

// UserQuota represents the get_user_quota API response
type UserQuota struct {
	ModelQuota           int   `json:"model_quota"`
	AnimationQuota       int   `json:"animation_quota"`
	ServerTS             int64 `json:"server_ts"`
	ImageProcessingQuota int   `json:"image_processing_quota"`
}

// ImageCutoutPoint 抠图顶点坐标（原图像素坐标，原点在图片左上角，支持整数或小数）
type ImageCutoutPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// ImageCutoutBox 抠图矩形框
type ImageCutoutBox struct {
	// Type 框类型：keep 保留 / remove 去除
	Type string `json:"type"`
	// Name 框名称，如 main product
	Name string `json:"name,omitempty"`
	// Category 框分类，如 subject
	Category string `json:"category,omitempty"`
	// Box 框坐标 [x1, y1, x2, y2]（左上角与右下角）
	Box []int32 `json:"box"`
}

// ImageCutoutBoxGroup 单张图片的矩形框抠图配置
type ImageCutoutBoxGroup struct {
	// Index 对应 image_list 的图片下标，从 0 开始
	Index int `json:"index"`
	// CoordType 坐标类型，如 pixel
	CoordType string `json:"coord_type,omitempty"`
	// MaterialType 材质类型，如 opaque
	MaterialType string `json:"material_type,omitempty"`
	// Boxes 该图片的抠图框列表
	Boxes []ImageCutoutBox `json:"boxes"`
}

// ImageCutoutPolygon 抠图多边形
type ImageCutoutPolygon struct {
	// Outer 外轮廓闭合顶点列表，至少 3 个
	Outer []ImageCutoutPoint `json:"outer"`
	// Holes 主体内部镂空洞（二维数组）：外层数组表示多个洞，内层数组表示单个洞的顶点列表
	Holes [][]ImageCutoutPoint `json:"holes,omitempty"`
}

// ImageCutoutPolygonGroup 单张图片的多边形抠图配置
type ImageCutoutPolygonGroup struct {
	// Index 对应 image_list 的图片下标，从 0 开始
	Index int `json:"index"`
	// MaterialType 材质类型：opaque 不透明主体（默认）/ transparent 透明半透明发光主体
	MaterialType string `json:"material_type,omitempty"`
	// Mode 单图路由模式：complex 模型精细抠图（默认）/ low_poly 多边形栅格化
	Mode string `json:"mode,omitempty"`
	// Polygons 主体前景多边形列表，多个多边形取并集；传空数组时输出全透明图
	Polygons []ImageCutoutPolygon `json:"polygons,omitempty"`
	// Exclude 全局干扰物剔除区域列表（如支架、水印），每个元素为该区域的顶点数组
	Exclude [][]ImageCutoutPoint `json:"exclude,omitempty"`
}

// ImageCutoutResult represents the image_cutout API response
type ImageCutoutResult struct {
	// ImageList 抠图结果图片的 COS URL 列表（带临时签名，24h 有效），按输入图片顺序返回
	ImageList []string `json:"image_list"`
	// Deprecated: 新协议已废弃 background_color，该字段恒为空字符串
	BackgroundColor string `json:"background_color"`
}

// CondPartAutofitResult represents the cond_part_autofit (裸模拆分) API response
type CondPartAutofitResult struct {
	// OutputObjPath 输出 obj 的 COS 路径（带临时签名，24h 有效）
	OutputObjPath string `json:"output_obj_path"`
	// BackgroundColor 最终使用的底色（英文色名）；算法未返回时为空字符串
	BackgroundColor string `json:"background_color"`
}

// ModelAutoMergeResult represents the model_auto_merge (模型自动合并) API response
type ModelAutoMergeResult struct {
	// OutputObjPath 合并后模型的 COS 路径（带临时签名，24h 有效）
	OutputObjPath string `json:"output_obj_path"`
	// ElapsedTime 算法耗时，单位秒
	ElapsedTime float64 `json:"elapsed_time"`
	// RefFilledParts 参考模型补齐的部件名列表；未传 ref_mesh_path 时为空
	RefFilledParts []string `json:"ref_filled_parts"`
	// PartBboxIou 部件名 -> 该部件与参考部件的 bbox IoU
	PartBboxIou map[string]float64 `json:"part_bbox_iou"`
	// MeanBboxIou 所有部件的平均 bbox IoU
	MeanBboxIou float64 `json:"mean_bbox_iou"`
}

// FailedReason represents the generation failure reason
type FailedReason struct {
	Code       int    `json:"code"`
	Reason     string `json:"reason"`
	RealReason string `json:"real_reason,omitempty"`
}

// LODFile represents a single LOD level output
type LODFile struct {
	ReduceLevel int    `json:"reduce_level"`
	DownloadURL string `json:"download_url"`
	PreviewImg  string `json:"preview_img,omitempty"`
	// Version 候选标识 version1/version2/...，按算法返回的原始次序编号，
	// 与 LODOutput.QcBestVersion 对应，用于定位质检选中了哪个候选
	Version string `json:"version,omitempty"`
}

// LODOutput represents the LOD output file collection
type LODOutput struct {
	LODFiles      []LODFile `json:"lod_files"`
	ZipFile       string    `json:"zip_file,omitempty"`
	DelTimes      int       `json:"del_times,omitempty"`
	DelCardIndexs []uint32  `json:"del_card_indexs,omitempty"`
	// 以下为 LOD 质检择优（EnableQC=true）时的结果字段，未开启质检时均为空
	// 空=未开启质检 / completed=全部候选出分 / partial=部分候选出分 /
	// failed=质检跑了但无候选出分 / call_failed=质检服务没调通
	QcStatus string `json:"qc_status,omitempty"`
	// QcBestVersion 质检选中的最优候选 version，可与 LODFile.Version 比对定位；兜底时为空
	QcBestVersion string `json:"qc_best_version,omitempty"`
	// QcFile 质检选中的单个候选（算法侧产物，实测为只含该候选的 zip）；兜底时为第一个候选
	QcFile string `json:"qc_file,omitempty"`
}

// ImageGen360Output represents the image to 360 output result
type ImageGen360Output struct {
	OutputView                *View  `json:"output_view,omitempty"`
	HorizontalViewVideo       string `json:"horizontal_view_video,omitempty"`
	VerticalViewVideo         string `json:"vertical_view_video,omitempty"`
	HorizontalViewVideoFrames string `json:"horizontal_view_video_frames,omitempty"`
}

// Text2Motion represents a single text-to-motion output
type Text2Motion struct {
	OutputModel string `json:"output_model,omitempty"`
	PreviewImg  string `json:"preview_img,omitempty"`
}

// FramingAIOutput represents the Framing AI output result
type FramingAIOutput struct {
	Text2MotionResult []Text2Motion `json:"text2_motion_result"`
	RewritePrompts    []string      `json:"rewrite_prompts,omitempty"`
	RewriteApplied    bool          `json:"rewrite_applied,omitempty"`
}

// FeedbackItem represents a single user feedback entry
type FeedbackItem struct {
	ResultIndex  int      `json:"result_index"`
	FeedbackType int      `json:"feedback_type"`
	Tags         []string `json:"tags,omitempty"`
	Content      string   `json:"content,omitempty"`
}

// ModelInfo represents the model asset information
type ModelInfo struct {
	ModelID           string             `json:"model_id"`
	ParentModelID     string             `json:"parent_model_id,omitempty"`
	Name              string             `json:"name"`
	Status            int                `json:"status"`
	NodeType          int                `json:"node_type"`
	CreateTS          int64              `json:"create_ts,omitempty"`
	CreateUser        string             `json:"create_user,omitempty"`
	WorksID           string             `json:"works_id,omitempty"`
	PreviewImg        string             `json:"preview_img,omitempty"`
	OutputModel       string             `json:"output_model,omitempty"`
	InputModel        string             `json:"input_model,omitempty"`
	InputVideo        string             `json:"input_video,omitempty"`
	TimeCost          int                `json:"time_cost,omitempty"`
	RemainingTime     int                `json:"remaining_time,omitempty"`
	WaitTime          int                `json:"wait_time,omitempty"`
	FailedReason      *FailedReason      `json:"failed_reason,omitempty"`
	LODOutput         *LODOutput         `json:"lod_output,omitempty"`
	ImageGen360Output *ImageGen360Output `json:"image_gen_360_output,omitempty"`
	FramingAIOutput   *FramingAIOutput   `json:"framing_ai_output,omitempty"`
	SegmentOutput     *SegmentOutput     `json:"segment_output,omitempty"` // 2D 拆分产物，仅 node_type=14 有值
	Params            interface{}        `json:"params,omitempty"`
	InputView         interface{}        `json:"input_view,omitempty"`
	AlgorithmModel    string             `json:"algorithm_model,omitempty"`
	PreviewModel      string             `json:"preview_model,omitempty"`
	Feedbacks         []FeedbackItem     `json:"feedbacks,omitempty"`
	ModelType         int                `json:"model_type,omitempty"`
	RewritePrompts    []string           `json:"rewrite_prompts,omitempty"`
}

// IsSuccess returns true if the model generation succeeded
func (m *ModelInfo) IsSuccess() bool {
	return m.Status == int(ModelStatusSuccess)
}

// IsFailed returns true if the model generation failed
func (m *ModelInfo) IsFailed() bool {
	return m.Status == int(ModelStatusFailed)
}

// IsPending returns true if the model is pending or running
func (m *ModelInfo) IsPending() bool {
	return m.Status == int(ModelStatusPending) || m.Status == int(ModelStatusRunning)
}

// ParseJSON parses a JSON byte slice into the appropriate struct
func ParseJSON(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

// ParseModelList parses the model list response
func ParseModelList(data map[string]interface{}) ([]ModelInfo, int) {
	var models []ModelInfo
	modelListRaw, ok := data["model_list"]
	if ok {
		if modelList, ok := modelListRaw.([]interface{}); ok {
			for _, m := range modelList {
				if mMap, ok := m.(map[string]interface{}); ok {
					modelInfo := parseModelInfo(mMap)
					models = append(models, modelInfo)
				}
			}
		}
	}
	totalCount := 0
	if count, ok := data["total_count"].(float64); ok {
		totalCount = int(count)
	}
	return models, totalCount
}

func parseModelInfo(m map[string]interface{}) ModelInfo {
	info := ModelInfo{}
	if v, ok := m["model_id"].(string); ok {
		info.ModelID = v
	}
	if v, ok := m["parent_model_id"].(string); ok {
		info.ParentModelID = v
	}
	if v, ok := m["name"].(string); ok {
		info.Name = v
	}
	if v, ok := m["status"].(float64); ok {
		info.Status = int(v)
	}
	if v, ok := m["node_type"].(float64); ok {
		info.NodeType = int(v)
	}
	if v, ok := m["create_ts"].(float64); ok {
		info.CreateTS = int64(v)
	}
	if v, ok := m["create_user"].(string); ok {
		info.CreateUser = v
	}
	if v, ok := m["works_id"].(string); ok {
		info.WorksID = v
	}
	if v, ok := m["preview_img"].(string); ok {
		info.PreviewImg = v
	}
	if v, ok := m["output_model"].(string); ok {
		info.OutputModel = v
	}
	if v, ok := m["input_model"].(string); ok {
		info.InputModel = v
	}
	if v, ok := m["input_video"].(string); ok {
		info.InputVideo = v
	}
	if v, ok := m["time_cost"].(float64); ok {
		info.TimeCost = int(v)
	}
	if v, ok := m["remaining_time"].(float64); ok {
		info.RemainingTime = int(v)
	}
	if v, ok := m["wait_time"].(float64); ok {
		info.WaitTime = int(v)
	}
	if v, ok := m["failed_reason"].(map[string]interface{}); ok {
		info.FailedReason = &FailedReason{
			Code:       int(getFloat64(v, "code", -1)),
			Reason:     getString(v, "reason", ""),
			RealReason: getString(v, "real_reason", ""),
		}
	}
	if v, ok := m["lod_output"].(map[string]interface{}); ok {
		info.LODOutput = parseLODOutput(v)
	}
	if v, ok := m["image_gen_360_output"].(map[string]interface{}); ok {
		info.ImageGen360Output = parseImageGen360Output(v)
	}
	if v, ok := m["framing_ai_output"].(map[string]interface{}); ok {
		info.FramingAIOutput = parseFramingAIOutput(v)
	}
	if v, ok := m["algorithm_model"].(string); ok {
		info.AlgorithmModel = v
	}
	if v, ok := m["preview_model"].(string); ok {
		info.PreviewModel = v
	}
	if v, ok := m["model_type"].(float64); ok {
		info.ModelType = int(v)
	}
	if v, ok := m["rewrite_prompts"].([]interface{}); ok {
		info.RewritePrompts = toStringSlice(v)
	}
	if v, ok := m["feedbacks"].([]interface{}); ok {
		info.Feedbacks = parseFeedbackItems(v)
	}
	return info
}

func parseLODOutput(m map[string]interface{}) *LODOutput {
	output := &LODOutput{}
	if v, ok := m["zip_file"].(string); ok {
		output.ZipFile = v
	}
	if v, ok := m["del_times"].(float64); ok {
		output.DelTimes = int(v)
	}
	if v, ok := m["del_card_indexs"].([]interface{}); ok {
		for _, idx := range v {
			if f, ok := idx.(float64); ok {
				output.DelCardIndexs = append(output.DelCardIndexs, uint32(f))
			}
		}
	}
	if lodFilesRaw, ok := m["lod_files"].([]interface{}); ok {
		for _, f := range lodFilesRaw {
			if fMap, ok := f.(map[string]interface{}); ok {
				lf := LODFile{
					ReduceLevel: int(getFloat64(fMap, "reduce_level", 0)),
					DownloadURL: getString(fMap, "download_url", ""),
					PreviewImg:  getString(fMap, "preview_img", ""),
				}
				output.LODFiles = append(output.LODFiles, lf)
			}
		}
	}
	return output
}

func parseImageGen360Output(m map[string]interface{}) *ImageGen360Output {
	output := &ImageGen360Output{}
	if v, ok := m["horizontal_view_video"].(string); ok {
		output.HorizontalViewVideo = v
	}
	if v, ok := m["vertical_view_video"].(string); ok {
		output.VerticalViewVideo = v
	}
	if v, ok := m["horizontal_view_video_frames"].(string); ok {
		output.HorizontalViewVideoFrames = v
	}
	if ov, ok := m["output_view"].(map[string]interface{}); ok {
		view := &View{
			MainView:       getString(ov, "main_view", ""),
			BackView:       getString(ov, "back_view", ""),
			LeftView:       getString(ov, "left_view", ""),
			RightView:      getString(ov, "right_view", ""),
			TopView:        getString(ov, "top_view", ""),
			BottomView:     getString(ov, "bottom_view", ""),
			FrontView:      getString(ov, "front_view", ""),
			FrontLeftView:  getString(ov, "front_left_view", ""),
			FrontRightView: getString(ov, "front_right_view", ""),
		}
		if view.MainView != "" || view.BackView != "" {
			output.OutputView = view
		}
	}
	return output
}

func parseFramingAIOutput(m map[string]interface{}) *FramingAIOutput {
	output := &FramingAIOutput{}
	if resultsRaw, ok := m["text2_motion_result"].([]interface{}); ok {
		for _, r := range resultsRaw {
			if rMap, ok := r.(map[string]interface{}); ok {
				t2m := Text2Motion{
					OutputModel: getString(rMap, "output_model", ""),
					PreviewImg:  getString(rMap, "preview_img", ""),
				}
				output.Text2MotionResult = append(output.Text2MotionResult, t2m)
			}
		}
	}
	if v, ok := m["rewrite_prompts"].([]interface{}); ok {
		output.RewritePrompts = toStringSlice(v)
	}
	if v, ok := m["rewrite_applied"].(bool); ok {
		output.RewriteApplied = v
	}
	return output
}

// toStringSlice converts an []interface{} of strings into []string.
func toStringSlice(raw []interface{}) []string {
	result := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok {
			result = append(result, s)
		}
	}
	return result
}

// parseFeedbackItems converts an []interface{} of feedback entries into []FeedbackItem.
func parseFeedbackItems(raw []interface{}) []FeedbackItem {
	items := make([]FeedbackItem, 0, len(raw))
	for _, item := range raw {
		fm, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		fb := FeedbackItem{
			ResultIndex:  int(getFloat64(fm, "result_index", 0)),
			FeedbackType: int(getFloat64(fm, "feedback_type", 0)),
			Content:      getString(fm, "content", ""),
		}
		if tagsRaw, ok := fm["tags"].([]interface{}); ok {
			fb.Tags = toStringSlice(tagsRaw)
		}
		items = append(items, fb)
	}
	return items
}

func getString(m map[string]interface{}, key, defaultVal string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultVal
}

func getFloat64(m map[string]interface{}, key string, defaultVal float64) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	return defaultVal
}

// SSEResult represents an SSE event frame
type SSEResult struct {
	Event string
	Data  interface{}
}

// WaitOptions represents the options for waiting for model completion
type WaitOptions struct {
	Interval float64 // Polling interval in seconds, default 2.0
	Timeout  int     // Timeout in seconds, default 600
}

// DefaultWaitOptions returns the default wait options
func DefaultWaitOptions() *WaitOptions {
	return &WaitOptions{
		Interval: 2.0,
		Timeout:  600,
	}
}

// GetInterval returns the interval, using default if 0
func (w *WaitOptions) GetInterval() time.Duration {
	if w.Interval <= 0 {
		w.Interval = 2.0
	}
	return time.Duration(w.Interval * float64(time.Second))
}
