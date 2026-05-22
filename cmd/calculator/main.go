package main

import (
	"fmt"

	"github.com/Okabe-from-BMSTU/go-ci-lab/pkg/mathutils"
)

func main() {
	fmt.Println("Add:", mathutils.Add(2, 3))
	fmt.Println("Subtract:", mathutils.Subtract(10, 4))
	fmt.Println("Multiply:", mathutils.Multiply(5, 6))
}
