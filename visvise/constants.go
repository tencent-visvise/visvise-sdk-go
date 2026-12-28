package visvise

// NodeType represents the node type enum
type NodeType int

const (
	NodeTypeReTopology   NodeType = 1  // Re-topology
	NodeTypeLOD          NodeType = 2  // LOD
	NodeTypeImgTo3DHigh  NodeType = 3  // Image to 3D (High)
	NodeTypeAnimation    NodeType = 4  // Framing AI Animation
	NodeTypeRigging      NodeType = 5  // Skeleton setup
	NodeTypeSkinning     NodeType = 6  // Skinning
	NodeTypeImgTo360     NodeType = 7  // Image to 360
	NodeTypeTexture      NodeType = 8  // Texture
	NodeTypeUV           NodeType = 9  // UV unwrap
	NodeTypeMeshRefine   NodeType = 10 // Mesh refine
	NodeTypeImgTo3DMid   NodeType = 11 // Image to 3D (Mid)
	NodeTypeImgToPose    NodeType = 12 // Image to Pose
	NodeTypeImgTo3DLow   NodeType = 13 // Image to 3D (Low)
	NodeTypeSegment2D    NodeType = 14 // 2D Segmentation
	NodeTypeAutoLUV      NodeType = 15 // Auto LUV (2UV, regenerate_model)
	NodeTypePreprocess2D NodeType = 16 // 2D Preprocess
	// NodeTypeReTopologyConnected 重拓扑-连通体：两段式自研重拓扑的第一段，产出连通体分组数据
	NodeTypeReTopologyConnected NodeType = 19
)

// PreprocessType represents the 2D preprocess type.
type PreprocessType int

const (
	PreprocessTypeStylized  PreprocessType = 1 // Stylized
	PreprocessTypePatterned PreprocessType = 2 // Pattern removal
)

// StyleType represents the source image style type.
type StyleType int

const (
	StyleTypeGrayscale StyleType = 1 // Grayscale
	StyleTypePixel     StyleType = 2 // Pixel
	StyleTypeRealistic StyleType = 3 // Realistic
	StyleTypeCartoon   StyleType = 4 // Cartoon figurine
)

// ImageCutoutMode represents the image cutout mode (image_cutout)
type ImageCutoutMode int

const (
	ImageCutoutModeDirect     ImageCutoutMode = 1 // 自动抠图（输出透明背景）
	ImageCutoutModeSolidColor ImageCutoutMode = 2 // 自动抠图（纯色底）
	// ImageCutoutModeBox 自定义区域抠图：服务端要求同时传入 boxes 或 polygons（二者互斥）
	ImageCutoutModeBox ImageCutoutMode = 3
)

// ModelStatus represents the model asset status code
type ModelStatus int

const (
	ModelStatusInvalid ModelStatus = 0 // Invalid
	ModelStatusPending ModelStatus = 1 // Waiting for generation
	ModelStatusRunning ModelStatus = 2 // Generating
	ModelStatusSuccess ModelStatus = 3 // Generation succeeded
	ModelStatusFailed  ModelStatus = 4 // Generation failed
)

// FaceType represents the face type enum
type FaceType int

const (
	FaceTypeTriangle FaceType = 1 // Triangle
	FaceTypeQuad     FaceType = 2 // Quad
)

// DetailLevel represents the detail level enum for re-topology
type DetailLevel int

const (
	DetailLevelLow    DetailLevel = 1 // Low
	DetailLevelMedium DetailLevel = 2 // Medium
	DetailLevelHigh   DetailLevel = 3 // High
)

// OutputModelFormat represents the output model format
type OutputModelFormat string

const (
	OutputModelFormatFBX OutputModelFormat = "fbx"
	OutputModelFormatOBJ OutputModelFormat = "obj"
	OutputModelFormatGLB OutputModelFormat = "glb"
	OutputModelFormatBVH OutputModelFormat = "bvh"
)

// MeshRefineMode represents the mesh refine mode
type MeshRefineMode int

const (
	MeshRefineModeOptimize MeshRefineMode = 1 // Optimize
	MeshRefineModeDensify  MeshRefineMode = 2 // Densify
)

// SegmentSplitType represents the 2D segmentation split type
type SegmentSplitType int

const (
	SegmentSplitFrontView SegmentSplitType = 1 // Front view (default)
	SegmentSplitFourView  SegmentSplitType = 2 // Multi view (back/left/right/top/bottom as provided)
)

// SegmentViewType represents the view type for 2D split re-edit operations
type SegmentViewType int

const (
	SegmentViewMain  SegmentViewType = 0 // Main view (front, default)
	SegmentViewLeft  SegmentViewType = 1 // Left view
	SegmentViewRight SegmentViewType = 2 // Right view
	SegmentViewBack  SegmentViewType = 3 // Back view
)

// MeshCategory represents the mesh category for rigging
type MeshCategory string

const (
	MeshCategoryHumanoid MeshCategory = "humanoid" // Humanoid (default)
	MeshCategoryTetrapod MeshCategory = "tetrapod" // Tetrapod (four-legged)
	MeshCategoryOther    MeshCategory = "other"
)

// AnimationSubType represents the animation sub-type
type AnimationSubType int

const (
	AnimationSubTypeVideo AnimationSubType = 1 // Video to animation
	AnimationSubTypeText  AnimationSubType = 2 // Text to animation
)

type ImageGen360Style string

const (
	GRAY_MODEL ImageGen360Style = "灰模"
	PHOTOREAL  ImageGen360Style = "超写实"
	Q_TOON     ImageGen360Style = "Q版卡通"
	PIXEL      ImageGen360Style = "像素风格"
)

type RiggingAlgoScenario int

const (
	RiggingAlgoScenarioAutoGen          RiggingAlgoScenario = 1 // 自动生成
	RiggingAlgoScenarioTemplateSkeleton RiggingAlgoScenario = 2 // 模板骨架
	RiggingAlgoScenarioAdditionalBones  RiggingAlgoScenario = 3 // 附加骨骼
)
