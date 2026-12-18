// Package mathutils provides basic integer arithmetic.
package mathutils

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}

// Subtract returns a minus b.
func Subtract(a, b int) int {
	return a - b
}

// Multiply returns the product of a and b.
func Multiply(a, b int) int {
	return a * b
}

// Divide returns a divided by b using integer division.
// It panics if b is zero.
func Divide(a, b int) int {
	return a / b
}
