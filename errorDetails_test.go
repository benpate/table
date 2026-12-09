package table

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

// testSecret is a value that stands for a credential stored in, or posted to, a table.
const testSecret = "s3cr3t-value-that-must-not-leak"

// errorText returns everything a reporter could store from an error: the message,
// the details, and the JSON form of every error in the chain.
func errorText(err error) string {

	result := ""

	for current := err; current != nil; current = errors.Unwrap(current) {
		encoded, _ := json.Marshal(current)
		result += current.Error() + "\n" + fmt.Sprintf("%+v", derp.Details(current)) + "\n" + string(encoded) + "\n"
	}

	return result
}

// TestDoEdit_ErrorOmitsPostedRow confirms that a refused write names the path, and
// carries none of the other values posted with it.
func TestDoEdit_ErrorOmitsPostedRow(t *testing.T) {

	table := newTestTable()

	err := table.DoEdit(mapof.Any{"name": testSecret, "age": "not-a-number"}, 0)

	require.Error(t, err)
	require.Contains(t, errorText(err), "data.0.age")
	require.NotContains(t, errorText(err), testSecret)
}

// TestDoEdit_IndexTooLarge_ErrorOmitsData confirms that an out-of-range index
// carries neither the posted row nor the rows already in the table.
func TestDoEdit_IndexTooLarge_ErrorOmitsData(t *testing.T) {

	table := newTestTable()
	table.Object.(*testDatabase).Data[0]["name"] = testSecret + "-stored"

	err := table.DoEdit(mapof.Any{"name": testSecret + "-posted", "age": 1}, 99)

	require.Error(t, err)
	require.NotContains(t, errorText(err), testSecret)
}

// TestDrawTable_RowError_OmitsData confirms that a row which cannot be read
// is named by its index, and that the table's rows stay out of the error.
func TestDrawTable_RowError_OmitsData(t *testing.T) {

	s := schema.New(schema.Array{
		Items: schema.Object{Properties: schema.ElementMap{"name": schema.String{}}},
	})
	f := testForm()

	// A plain slice of maps fails on the first row (see AGENTS.md)
	data := []map[string]any{{"name": testSecret}}
	table := New(&s, &f, &data, "", testIconProvider{}, "http://localhost/table")

	_, err := table.DrawViewString()

	require.Error(t, err)
	require.NotContains(t, errorText(err), testSecret)
}
