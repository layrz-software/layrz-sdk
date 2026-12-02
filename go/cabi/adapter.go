package main

import (
	"fmt"

	"github.com/layrz-software/layrz-sdk/go/v4/lcl"
)

// perform evaluates a request document and returns the JSON result text. It never panics: any panic is
// converted into the same "Invalid arguments - <message>" JSON string the Python engine returns for exceptions.
func perform(input []byte) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = lcl.InvalidArguments(fmt.Sprintf("%v", r))
		}
	}()
	return lcl.PerformJSON(input)
}
