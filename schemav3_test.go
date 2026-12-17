package swag

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sv-tools/openapi/spec"
)

func TestBuildCustomSchemaV3Array(t *testing.T) {
	schema, err := BuildCustomSchemaV3([]string{ARRAY, STRING})
	require.NoError(t, err)
	require.NotNil(t, schema.Spec.Items)
	require.NotNil(t, schema.Spec.Items.Schema)
	assert.Equal(t, &spec.SingleOrArray[string]{STRING}, schema.Spec.Items.Schema.Spec.Type)
	assert.Nil(t, schema.Spec.AdditionalProperties)
}
