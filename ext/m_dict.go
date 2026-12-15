package ext

// MDict maps keys to vectors. Copies share the map and stored slices.
// Concurrent use is unsafe.
type MDict[K comparable, V any] map[K]Vec[V]

// MDict_ creates an empty MDict with the specified capacity.
func MDict_[K comparable, V any](capacity int) MDict[K, V] {
	return make(map[K]Vec[V], capacity)
}

// MDictOf copies entries into a new map; value slices remain shared.
// Coordinate mutation of those slices while aliases are in use.
func MDictOf[K comparable, V any](kvs ...KV[K, Vec[V]]) MDict[K, V] {
	m := make(map[K]Vec[V], len(kvs))
	for _, kv := range kvs {
		m[kv.K] = kv.V
	}
	return m
}

// Iter returns an iterator over the shared source.
func (d MDict[K, V]) Iter() Iter[KV[K, Vec[V]]] {
	return Iter[KV[K, Vec[V]]]{ts: d}
}

// ForEach calls fn for each element.
func (d MDict[K, V]) ForEach(fn func(KV[K, Vec[V]])) {
	for k, v := range d {
		fn(KV_(k, v))
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (d MDict[K, V]) ForEachWhile(fn func(KV[K, Vec[V]]) bool) bool {
	for k, v := range d {
		if !fn(KV_(k, v)) {
			return false
		}
	}
	return true
}

// Len returns the number of elements.
func (d MDict[K, V]) Len() int {
	return len(d)
}

// Empty reports whether the container has no elements.
func (d MDict[K, V]) Empty() bool {
	return d.Len() == 0
}

// Load returns the shared slice for key, or none. The view may change on mutation; synchronize
// access to shared elements.
func (d MDict[K, V]) Load(key K) Opt[Vec[V]] {
	v, b := d[key]
	return Opt_(v, b)
}

// Store appends value to the vector for key.
func (d MDict[K, V]) Store(key K, value V) {
	d[key] = append(d[key], value)
}

// MStore appends values to the vector for key.
func (d MDict[K, V]) MStore(key K, values ...V) {
	d[key] = append(d[key], values...)
}

// LoadOrMStore stores the supplied slice if absent and returns the previous shared slice as an
// option. Coordinate mutation of shared storage.
func (d MDict[K, V]) LoadOrMStore(key K, values ...V) Opt[Vec[V]] {
	v, b := d[key]
	if !b {
		d[key] = values
	}
	return Opt_(v, b)
}

// LoadAndDelete removes key and returns its former slice as an option without copying;
// existing aliases remain shared.
func (d MDict[K, V]) LoadAndDelete(key K) Opt[Vec[V]] {
	v, b := d[key]
	if b {
		delete(d, key)
	}
	return Opt_(v, b)
}

// Delete removes the entry for key.
func (d MDict[K, V]) Delete(key K) {
	delete(d, key)
}

// ToVec returns entries in a new vector with unspecified order; stored slices remain shared.
func (d MDict[K, V]) ToVec() Vec[KV[K, Vec[V]]] {
	vec := Vec_[KV[K, Vec[V]]](d.Len())
	for k, v := range d {
		vec.Append(KV_(k, v))
	}
	return vec
}

// Keys returns keys in a new vector with unspecified order.
func (d MDict[K, V]) Keys() Vec[K] {
	vec := Vec_[K](d.Len())
	for k := range d {
		vec.Append(k)
	}
	return vec
}

// Values returns value vectors in a new vector with unspecified order; stored slices remain shared.
func (d MDict[K, V]) Values() Vec[Vec[V]] {
	vec := Vec_[Vec[V]](d.Len())
	for _, v := range d {
		vec.Append(v)
	}
	return vec
}

// Clear removes all elements.
func (d MDict[K, V]) Clear() {
	clear(d)
}

// AppendSelf appends kv.V to the vector for kv.K and returns the updated MDict.
func (d MDict[K, V]) AppendSelf(kv KV[K, V]) MDict[K, V] {
	if d == nil {
		d = MDict_[K, V](1)
	}
	k, v := kv.D()
	d[k] = append(d[k], v)
	return d
}

// D returns the shared mutable map; callers must synchronize concurrent mutation.
func (d MDict[K, V]) D() map[K]Vec[V] {
	return d
}
