package ext

// OptVec holds elements and a presence bitmap; it currently has no public operations.
type OptVec[E any] struct {
	opt BytesBitMap
	es  []E
}
