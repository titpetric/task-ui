#!/bin/sh
# The checkout's pipelines need phpscript, splint, ruleslint, mig and gotestsum.
set -eu

CGO_ENABLED=0 go install github.com/titpetric/phpscript@latest
CGO_ENABLED=0 go install github.com/titpetric/tools/splint@main
CGO_ENABLED=0 go install github.com/titpetric/tools/ruleslint@main
CGO_ENABLED=0 go install github.com/go-bridget/mig@latest
CGO_ENABLED=0 go install gotest.tools/gotestsum@latest
