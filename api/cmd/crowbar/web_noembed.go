//go:build noEmbed

package main

import "embed"

func embeddedWeb() embed.FS {
	return embed.FS{}
}
