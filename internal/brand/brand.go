// Package brand defines the product name used by installation surfaces.
package brand

import "strings"

const Name = "takk"
const ReviewArgs = "quickstart --no-demo --no-browser"
const ReviewCommand = Name + " " + ReviewArgs

// The IANA root-zone list of 2026-12-04 did not delegate the board suffix.
// Recheck the list and update the setup card if changing this hostname.
const DomainHost = "takk.board"

func LocalHost() string { return Name + ".localhost" }

func EnvPrefix() string { return strings.ToUpper(Name) + "_" }
