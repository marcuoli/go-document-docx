package opc

import (
	"fmt"
	"math"
	"strconv"

	"github.com/beevik/etree"
)

// NextID advances a numeric document identifier without wrapping.
func NextID(current *int) error {
	if *current == math.MaxInt {
		return fmt.Errorf("document identifier range exhausted")
	}
	*current += 1
	return nil
}

// NumberingMaxima returns the highest abstract and instance IDs. An empty
// part starts at -1 and 0 because abstract ID zero is valid but numId zero
// disables numbering. Invalid IDs abort allocation.
func NumberingMaxima(root *etree.Element) (int, int, error) {
	highest := func(tag string, initial int) (int, error) {
		for _, e := range Elements(root, Word, tag) {
			id, err := strconv.Atoi(Attr(e, Word, tag+"Id"))
			if err != nil {
				return 0, err
			}
			initial = max(initial, id)
		}
		return initial, nil
	}
	abstract, err := highest("abstractNum", -1)
	if err != nil {
		return 0, 0, err
	}
	instance, err := highest("num", 0)
	return abstract, instance, err
}
