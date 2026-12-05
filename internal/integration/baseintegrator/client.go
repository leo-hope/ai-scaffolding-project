// Package baseintegrator contains shared external-client behavior.
package baseintegrator

import "net/url"

func Resolve(baseURL, path string) (string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	pathURL, err := url.Parse(path)
	if err != nil {
		return "", err
	}
	return base.ResolveReference(pathURL).String(), nil
}
