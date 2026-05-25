package curve

import "github.com/shiiit/Ed25519/field"

type ExtendedPoint struct {
	X, Y, Z, T field.FieldElement
}

var D field.FieldElement 

