package occlusion

import "sort"

// QueryManager models a GPU occlusion query queue with a fixed frame latency.
// Results are immutable snapshots: the pose and scene revision captured when
// the query was issued travel with the visibility bit.
type QueryManager struct {
	latency  int
	nextSeq  int
	inFlight []Query
	latest   map[string]Query
}

func NewQueryManager(latency int) *QueryManager {
	if latency < 1 {
		latency = 1
	}
	return &QueryManager{
		latency: latency,
		nextSeq: 1,
		latest:  make(map[string]Query),
	}
}

func (m *QueryManager) Issue(frame int, objectID string, pose Pose, revision uint64, visible bool) Query {
	q := Query{
		Seq:            m.nextSeq,
		ObjectID:       objectID,
		IssuedFrame:    frame,
		AvailableFrame: frame + m.latency,
		Pose:           pose,
		SceneRevision:  revision,
		Visible:        visible,
	}
	m.nextSeq++
	m.inFlight = append(m.inFlight, q)
	return q
}

// Complete returns every query that became readable by frame and promotes it
// to the object's latest result. Return order is stable by sequence number.
func (m *QueryManager) Complete(frame int) []Query {
	ready := make([]Query, 0)
	pending := m.inFlight[:0]
	for _, q := range m.inFlight {
		if q.AvailableFrame <= frame {
			ready = append(ready, q)
			m.latest[q.ObjectID] = q
		} else {
			pending = append(pending, q)
		}
	}
	m.inFlight = pending
	sort.Slice(ready, func(i, j int) bool { return ready[i].Seq < ready[j].Seq })
	return ready
}

func (m *QueryManager) Latest(objectID string) (Query, bool) {
	q, ok := m.latest[objectID]
	return q, ok
}

func (m *QueryManager) InFlight(objectID string) bool {
	for _, q := range m.inFlight {
		if q.ObjectID == objectID {
			return true
		}
	}
	return false
}

func (m *QueryManager) InFlightCount() int {
	return len(m.inFlight)
}
