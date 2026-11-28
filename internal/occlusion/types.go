package occlusion

import "math"

const (
	StatusPassNewObject   = "pass_new_object"
	StatusPassPending     = "pass_pending"
	StatusPassStale       = "pass_stale"
	StatusPassVisible     = "pass_visible"
	StatusCullFreshHidden = "cull_fresh_occluded"

	ReasonExpired      = "result_expired"
	ReasonPoseChanged  = "pose_changed"
	ReasonSceneChanged = "scene_changed"
)

type Vec2 struct {
	X float64 `json:"X"`
	Y float64 `json:"Y"`
}

type Pose struct {
	Eye Vec2    `json:"Eye"`
	Yaw float64 `json:"Yaw"`
	FOV float64 `json:"FOV"`
	Far float64 `json:"Far"`
}

func (p Pose) Equal(other Pose) bool {
	const epsilon = 1e-9
	return math.Abs(p.Eye.X-other.Eye.X) <= epsilon &&
		math.Abs(p.Eye.Y-other.Eye.Y) <= epsilon &&
		math.Abs(p.Yaw-other.Yaw) <= epsilon &&
		math.Abs(p.FOV-other.FOV) <= epsilon &&
		math.Abs(p.Far-other.Far) <= epsilon
}

type Config struct {
	LatencyFrames   int `json:"latencyFrames"`
	TotalFrames     int `json:"totalFrames"`
	BugDemoFrame    int `json:"bugDemoFrame"`
	KeyFrame        int `json:"keyFrame"`
	NaiveHistoryTTL int `json:"naiveHistoryTTL"`
}

func DefaultConfig() Config {
	return Config{
		LatencyFrames:   3,
		TotalFrames:     24,
		BugDemoFrame:    17,
		KeyFrame:        18,
		NaiveHistoryTTL: 12,
	}
}

type Query struct {
	Seq            int    `json:"Seq"`
	ObjectID       string `json:"ObjectID"`
	IssuedFrame    int    `json:"IssuedFrame"`
	AvailableFrame int    `json:"AvailableFrame"`
	Pose           Pose   `json:"Pose"`
	SceneRevision  uint64 `json:"SceneRevision"`
	Visible        bool   `json:"Visible"`
}

type Candidate struct {
	ObjectID     string   `json:"objectId"`
	Status       string   `json:"status"`
	Render       bool     `json:"render"`
	Cull         bool     `json:"cull"`
	Stale        bool     `json:"stale"`
	StaleReasons []string `json:"staleReasons,omitempty"`
	Pending      bool     `json:"pending"`
	NewObject    bool     `json:"newObject"`
	QueryAge     int      `json:"queryAge"`
	QueryFrame   int      `json:"queryFrame"`
	TruthVisible bool     `json:"truthVisible"`
	NaiveCull    bool     `json:"naiveCull"`
	NaiveStatus  string   `json:"naiveStatus"`
}

type Frame struct {
	Frame             int         `json:"frame"`
	Camera            Pose        `json:"camera"`
	SceneRevision     uint64      `json:"sceneRevision"`
	Candidates        []Candidate `json:"candidates"`
	PassedObjectIDs   []string    `json:"passedObjectIds"`
	CulledObjectIDs   []string    `json:"culledObjectIds"`
	StaleObjectIDs    []string    `json:"staleObjectIds"`
	PendingObjectIDs  []string    `json:"pendingObjectIds"`
	NewObjectIDs      []string    `json:"newObjectIds"`
	SafeFalseCullIDs  []string    `json:"safeFalseCullObjectIds"`
	NaiveFalseCullIDs []string    `json:"naiveFalseCullObjectIds"`
	CompletedQueries  []Query     `json:"completedQueries,omitempty"`
}

type Run struct {
	Config Config
	Frames []Frame
	Report Report
}
