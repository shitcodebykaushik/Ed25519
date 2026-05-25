package field

type FieldElement [5]uint64

func select64(cond, x, y uint64) uint64 {
	mask := -cond
	return (x & mask) | (y &^ mask)
}

// In field/field.go — stub out the API
func Add(a, b FieldElement) FieldElement { return FieldElement{} }
func Sub(a, b FieldElement) FieldElement { return FieldElement{} }
func Mul(a, b FieldElement) FieldElement { return FieldElement{} }
func Square(a FieldElement) FieldElement { return FieldElement{} }
func Invert(a FieldElement) FieldElement { return FieldElement{} }
