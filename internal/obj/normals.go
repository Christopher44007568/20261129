package obj

// correctNormals first flips normals that are uniformly reversed, then adds
// corner-local duplicates only where a shared normal has mixed usage. This
// keeps valid smooth-normal groups and correctly oriented faces untouched.
func (a *Audit) correctNormals(work []workTriangle) {
	a.normals = append([]Vec3(nil), a.Original.Normals...)
	bad := make([]bool, len(work))

	type vote struct {
		Sum      float64
		Positive int
		Negative int
	}
	votes := make([]vote, len(a.normals))
	for i := range work {
		t := &work[i]
		if t.degenerate || t.hintCount == 0 {
			continue
		}
		weight := t.area / float64(t.hintCount)
		for _, ref := range t.Refs {
			if ref.VN < 0 || ref.VN >= len(a.normals) {
				continue
			}
			n := normalize(a.normals[ref.VN])
			d := n.Dot(t.geoNormal)
			if d < -geomEpsilon {
				bad[i] = true
			}
			votes[ref.VN].Sum += d * weight
			if d > geomEpsilon {
				votes[ref.VN].Positive++
			} else if d < -geomEpsilon {
				votes[ref.VN].Negative++
			}
		}
	}

	for i, v := range votes {
		if v.Negative > 0 && v.Positive == 0 && v.Sum < 0 {
			a.normals[i] = a.normals[i].Mul(-1)
		}
	}

	for i := range work {
		if !bad[i] {
			continue
		}
		t := &work[i]
		t.normalFixed = true
		for k := range t.Refs {
			ref := &t.Refs[k]
			if ref.VN < 0 || ref.VN >= len(a.normals) {
				continue
			}
			n := a.normals[ref.VN]
			if normalize(n).Dot(t.geoNormal) >= -geomEpsilon {
				continue
			}
			fixed := n.Mul(-1).Normalize()
			ref.VN = len(a.Original.Normals) + len(a.extraNormals)
			a.extraNormals = append(a.extraNormals, fixed)
		}
	}
}
