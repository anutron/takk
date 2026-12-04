// Package brand defines the product name used by installation surfaces.
package brand

import "strings"

const Name = "takk"

func EnvPrefix() string { return strings.ToUpper(Name) + "_" }
