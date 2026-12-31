package validator_test

import (
	"testing"

	groupModel "sl-api/api/model/group"
	errorsCommon "sl-api/api/routes/common/errors"
	testUtil "sl-api/util/test"
	validatorUtil "sl-api/util/validator"
)

func TestTimezone_AcceptsIANANames(t *testing.T) {
	t.Parallel()

	for _, timezone := range []string{"Europe/Lisbon", "Asia/Kolkata", "UTC"} {
		form := &groupModel.Form{Name: "Home", Timezone: timezone}
		testUtil.NoError(t, validatorUtil.New().Struct(form))
	}
}

func TestTimezone_RejectsAnythingElse(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"":             errorsCommon.CodeRequired,
		"Local":        errorsCommon.CodeInvalidTimezone,
		"-03:00":       errorsCommon.CodeInvalidTimezone,
		"Mars/Olympus": errorsCommon.CodeInvalidTimezone,
	}

	for timezone, code := range cases {
		form := &groupModel.Form{Name: "Home", Timezone: timezone}
		items := validatorUtil.ToErrResponse(validatorUtil.New().Struct(form))
		testUtil.Equal(t, len(items), 1)
		testUtil.Equal(t, items[0].Code, code)
		testUtil.Equal(t, items[0].Meta["field"], any("timezone"))
	}
}
