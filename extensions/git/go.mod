module github.com/char2cs/crowbar/extensions/git

go 1.25.5

require go.bytecodealliance.org/cm v0.3.0

require gopkg.in/yaml.v3 v3.0.1

require github.com/char2cs/crowbar/extensions/guest v0.0.0

replace github.com/char2cs/crowbar/extensions/guest => ../guest
