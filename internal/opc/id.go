package opc

import (
	"fmt"
	"math"
)

// NextID advances a numeric document identifier without wrapping.
func NextID(current *int) error {
	if *current == math.MaxInt {
		return fmt.Errorf("document identifier range exhausted")
	}
	*current += 1
	return nil
}
