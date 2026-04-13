package main

import (
	"fmt"

	"github.com/tobyrushton/COMP3931/pkg/bundler/testdata/aws/go/lib"
)

// very simple go application that imports a local module and uses an external module.
// this is used to test that the bundler can correctly build internal and external dependencies.
func main() {
	fmt.Println(lib.GetSampleQuote())
}
