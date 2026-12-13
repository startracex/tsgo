package project

import (
	"testing"

	"github.com/startracex/tsgo/pkg/contentmapper"
	"github.com/startracex/tsgo/pkg/core"
	"github.com/startracex/tsgo/pkg/locale"
	"github.com/startracex/tsgo/pkg/tsoptions"
	"github.com/startracex/tsgo/pkg/tspath"
	"gotest.tools/v3/assert"
)

func TestContentMapperProjectsWithClosedHost(t *testing.T) {
	t.Parallel()
	host := contentmapper.NewHost(t.Context(), nil, locale.Default)
	assert.NilError(t, host.Close())

	config := tsoptions.NewParsedCommandLine(&core.CompilerOptions{}, nil, nil, "/project", tspath.CaseSensitive)
	config.ParsedConfig.ContentMappers = []*contentmapper.Mapper{{}}
	assert.Assert(t, newContentMapperProjects(host, config, nil) == nil)
}
