// Package img contains image metadata shared by image adapters.
package img

type Metadata struct {
	ContentType string
	Width       int
	Height      int
}
