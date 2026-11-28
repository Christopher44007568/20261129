package main

import "sort"

// batch groups every instance sharing one material key.
type batch struct {
	material Material
	objects  []*Object // kept sorted by stable ID
}

// Batcher merges objects into material batches while preserving the depth and
// alpha ordering rules of the per-object renderer.
type Batcher struct {
	batches map[Material]*batch
	order   []Material // stable material insertion order
}

func NewBatcher() *Batcher {
	return &Batcher{batches: make(map[Material]*batch)}
}

// Add inserts an object into its material batch.
func (b *Batcher) Add(o *Object) {
	bt, ok := b.batches[o.Material]
	if !ok {
		bt = &batch{material: o.Material}
		b.batches[o.Material] = bt
		b.order = append(b.order, o.Material)
	}
	bt.objects = insertByID(bt.objects, o)
}

// Remove detaches an object from whatever batch currently holds it.
func (b *Batcher) Remove(o *Object) bool {
	bt, ok := b.batches[o.Material]
	if !ok {
		return false
	}
	idx := indexByID(bt.objects, o.ID)
	if idx < 0 {
		return false
	}
	bt.objects = append(bt.objects[:idx], bt.objects[idx+1:]...)
	return true
}

// Migrate moves a single instance after a local material edit. Only that
// instance changes buckets; every other object and its stable ID stay put.
// oldMat must be the material the batcher last indexed the object under.
func (b *Batcher) Migrate(o *Object, oldMat Material) {
	if oldMat == o.Material {
		return
	}
	if bt, ok := b.batches[oldMat]; ok {
		if idx := indexByID(bt.objects, o.ID); idx >= 0 {
			bt.objects = append(bt.objects[:idx], bt.objects[idx+1:]...)
		}
	}
	b.Add(o)
}

// SetMaterial edits one object's material and migrates just that instance.
func (b *Batcher) SetMaterial(o *Object, mat Material) {
	old := o.Material
	o.Material = mat
	b.Migrate(o, old)
}

// BatchCount reports the number of live material buckets.
func (b *Batcher) BatchCount() int { return len(b.order) }

// IDsFor returns the stable IDs currently stored under a material key.
func (b *Batcher) IDsFor(mat Material) []uint64 {
	bt, ok := b.batches[mat]
	if !ok {
		return nil
	}
	ids := make([]uint64, len(bt.objects))
	for i, o := range bt.objects {
		ids[i] = o.ID
	}
	return ids
}

// RenderBatched draws through merged buckets.
//
// Opaque buckets are issued as merged draws; the (depth, stable ID) test makes
// their result independent of bucket traversal order. Transparent buckets are
// split into depth-sorted runs so each fragment is blended far-to-near exactly
// as the reference path does, which means merging never changes alpha order.
func RenderBatched(b *Batcher, w, h int) *Framebuffer {
	fb := NewFramebuffer(w, h)

	// Pass 1: merged opaque draws, one per material bucket.
	for _, key := range b.order {
		bt := b.batches[key]
		if bt.material.Transparent() {
			continue
		}
		for _, o := range bt.objects {
			fb.rasterize(o)
		}
	}

	// Pass 2: transparent runs. A run is a maximal segment of the global
	// far-to-near order that shares a material, so each run is one merged
	// draw while blending order stays identical to the reference path.
	ordered := b.transparentObjects()
	for len(ordered) > 0 {
		mat := ordered[0].Material
		end := 1
		for end < len(ordered) && ordered[end].Material == mat {
			end++
		}
		for _, o := range ordered[:end] {
			fb.rasterize(o)
		}
		ordered = ordered[end:]
	}

	return fb
}

func (b *Batcher) transparentObjects() []*Object {
	var all []*Object
	for _, key := range b.order {
		bt := b.batches[key]
		if bt.material.Transparent() {
			all = append(all, bt.objects...)
		}
	}
	sort.SliceStable(all, func(i, j int) bool {
		a, c := all[i], all[j]
		if a.Z != c.Z {
			return a.Z > c.Z
		}
		return a.ID < c.ID
	})
	return all
}

func insertByID(list []*Object, o *Object) []*Object {
	idx := sort.Search(len(list), func(i int) bool {
		return list[i].ID >= o.ID
	})
	list = append(list, nil)
	copy(list[idx+1:], list[idx:])
	list[idx] = o
	return list
}

func indexByID(list []*Object, id uint64) int {
	idx := sort.Search(len(list), func(i int) bool {
		return list[i].ID >= id
	})
	if idx < len(list) && list[idx].ID == id {
		return idx
	}
	return -1
}
