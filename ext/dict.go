package ext

import (
	"fmt"
	"maps"
)

// KV holds a key-value pair.
type KV[K comparable, V any] struct {
	K K `json:"k"`
	V V `json:"v"`
}

// KV_ constructs a KV value.
func KV_[K comparable, V any](k K, v V) KV[K, V] {
	return KV[K, V]{k, v}
}

// D returns the key and value.
func (kv KV[K, V]) D() (K, V) {
	return kv.K, kv.V
}

// String returns a textual representation.
func (kv KV[K, V]) String() string {
	return fmt.Sprintf("{%v:%v}", kv.K, kv.V)
}

// Dict is a map-backed dictionary. Use Dict_ or DictOf to initialize before mutating.
// Copies share the underlying map. Concurrent use is unsafe.
type Dict[K comparable, V any] map[K]V

// Dict_ creates an empty Dict with the specified capacity.
func Dict_[K comparable, V any](capacity int) Dict[K, V] {
	return make(Dict[K, V], capacity)
}

// DictOf constructs a Dict from the supplied key-value pairs.
func DictOf[K comparable, V any](kvs ...KV[K, V]) Dict[K, V] {
	m := Dict_[K, V](len(kvs))
	for _, kv := range kvs {
		m[kv.K] = kv.V
	}
	return m
}

// Iter returns an iterator over the shared source.
func (d Dict[K, V]) Iter() Iter[KV[K, V]] {
	return Iter[KV[K, V]]{ts: d}
}

// ForEach calls fn for each element.
func (d Dict[K, V]) ForEach(fn func(KV[K, V])) {
	for k, v := range d {
		fn(KV_(k, v))
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (d Dict[K, V]) ForEachWhile(fn func(KV[K, V]) bool) bool {
	for k, v := range d {
		if !fn(KV_(k, v)) {
			return false
		}
	}
	return true
}

// Len returns the number of elements.
func (d Dict[K, V]) Len() int {
	return len(d)
}

// Empty reports whether the container has no elements.
func (d Dict[K, V]) Empty() bool {
	return d.Len() == 0
}

// Contains reports whether key is present.
func (d Dict[K, V]) Contains(key K) bool {
	_, ok := d[key]
	return ok
}

// Load returns the value for key, or none if absent.
func (d Dict[K, V]) Load(key K) Opt[V] {
	v, b := d[key]
	return Opt_(v, b)
}

// Store sets the value for key.
func (d Dict[K, V]) Store(key K, value V) {
	d[key] = value
}

// LoadOrStore stores value if absent and returns the previous value as an option.
func (d Dict[K, V]) LoadOrStore(key K, value V) Opt[V] {
	v, b := d[key]
	if !b {
		d[key] = value
	}
	return Opt_(v, b)
}

// LoadOrStoreFunc stores fn() if key is absent and returns the previous value as an option.
func (d Dict[K, V]) LoadOrStoreFunc(key K, fn func() V) Opt[V] {
	v, b := d[key]
	if !b {
		d[key] = fn()
	}
	return Opt_(v, b)
}

// GetOrInsert returns the existing value for key, or computes, stores, and returns fn() if absent.
func (d Dict[K, V]) GetOrInsert(key K, fn func() V) V {
	if v, ok := d[key]; ok {
		return v
	}
	v := fn()
	d[key] = v
	return v
}

// Delete removes the entry for key.
func (d Dict[K, V]) Delete(key K) {
	delete(d, key)
}

// Deletes removes the entries for all supplied keys.
func (d Dict[K, V]) Deletes(keys ...K) {
	for _, key := range keys {
		delete(d, key)
	}
}

// DeleteFunc removes every entry for which fn returns true.
func (d Dict[K, V]) DeleteFunc(fn func(K, V) bool) {
	maps.DeleteFunc(d, fn)
}

// Merge copies all entries from other into d, overwriting existing keys.
func (d Dict[K, V]) Merge(other Dict[K, V]) {
	if len(other) == 0 {
		return
	}
	maps.Copy(d, other)
}

// EqualFunc reports whether d and other contain the same keys with values equal under eq.
func (d Dict[K, V]) EqualFunc(other Dict[K, V], eq func(V, V) bool) bool {
	return maps.EqualFunc(d, other, eq)
}

// Clone returns an independent shallow copy.
func (d Dict[K, V]) Clone() Dict[K, V] {
	if d == nil {
		return Dict_[K, V](0)
	}
	return maps.Clone(d)
}

// LoadAndDelete removes key and returns its previous value as an option.
func (d Dict[K, V]) LoadAndDelete(key K) Opt[V] {
	v, b := d[key]
	if b {
		delete(d, key)
	}
	return Opt_(v, b)
}

// ToVec returns entries in a new vector with unspecified order; element copies are shallow.
func (d Dict[K, V]) ToVec() Vec[KV[K, V]] {
	vec := Vec_[KV[K, V]](d.Len())
	for k, v := range d {
		vec.Append(KV_(k, v))
	}
	return vec
}

// Keys returns keys in a new vector with unspecified order.
func (d Dict[K, V]) Keys() Vec[K] {
	vec := Vec_[K](d.Len())
	for k := range d {
		vec.Append(k)
	}
	return vec
}

// KeySet returns keys in a new set.
func (d Dict[K, V]) KeySet() Set[K] {
	set := Set_[K](d.Len())
	for k := range d {
		set[k] = Unit{}
	}
	return set
}

// Values returns values in a new vector with unspecified order; element copies are shallow.
func (d Dict[K, V]) Values() Vec[V] {
	vec := Vec_[V](d.Len())
	for _, v := range d {
		vec.Append(v)
	}
	return vec
}

// Clear removes all elements.
func (d Dict[K, V]) Clear() {
	clear(d)
}

// AppendSelf adds an element and returns the updated container.
func (d Dict[K, V]) AppendSelf(kv KV[K, V]) Dict[K, V] {
	if d == nil {
		d = Dict_[K, V](1)
	}
	d[kv.K] = kv.V
	return d
}

// D returns the shared mutable map; callers must synchronize concurrent mutation.
func (d Dict[K, V]) D() map[K]V {
	return d
}
