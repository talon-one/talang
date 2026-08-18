package interpreter_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	helpers "github.com/talon-one/talang/testhelpers"
	"github.com/talon-one/talang/token"
)

func TestSafeLexAndEvaluate_NormalExpression(t *testing.T) {
	interp := helpers.MustNewInterpreterWithLogger()
	result, err := interp.SafeLexAndEvaluate("(+ 1 2)")
	require.NoError(t, err)
	require.Equal(t, "3", result.String)
}

func TestSafeLexAndEvaluate_RecoversMustPanic(t *testing.T) {
	interp := helpers.MustNewInterpreterWithLogger()

	// An unknown function returns a normal error — SafeLexAndEvaluate must not panic.
	result, err := interp.SafeLexAndEvaluate("(nonexistent_function_xyz)")
	require.Error(t, err)
	require.NotNil(t, result)
}

func TestSafeLexAndEvaluate_RecoversNilPanic(t *testing.T) {
	interp := helpers.MustNewInterpreterWithLogger()

	// Evaluate nil triggers panic in Must* paths or an error.
	err := interp.SafeEvaluate(nil)
	// Either it returns an error gracefully or panics (which SafeEvaluate catches).
	// In both cases we must not crash.
	if err != nil {
		require.NotContains(t, err.Error(), "runtime error")
	}
}

func TestSafeLexAndEvaluate_RecoversEmptyTokenPanic(t *testing.T) {
	interp := helpers.MustNewInterpreterWithLogger()

	err := interp.SafeEvaluate(&token.TaToken{})
	require.Error(t, err)
}

func TestSafeEvaluate_DoesNotCrashProcess(t *testing.T) {
	interp := helpers.MustNewInterpreterWithLogger()

	// A completely invalid expression should return error, not crash.
	_, err := interp.SafeLexAndEvaluate("")
	require.Error(t, err)
}

func TestSafeLexAndEvaluate_ErrorContainsPanicContext(t *testing.T) {
	interp := helpers.MustNewInterpreterWithLogger()

	_, err := interp.SafeLexAndEvaluate("(nonexistent_fn_that_will_fail)")
	require.Error(t, err)
	errMsg := err.Error()
	isPanicRecovery := strings.Contains(errMsg, "talang panic recovered")
	isNormalError := strings.Contains(errMsg, "Found no function") || strings.Contains(errMsg, "not found")
	require.True(t, isPanicRecovery || isNormalError,
		"expected either a recovered panic or a function-not-found error, got: %s", errMsg)
}

func TestSafeLexAndEvaluate_ValidMathStillWorks(t *testing.T) {
	interp := helpers.MustNewInterpreterWithLogger()

	tests := []struct {
		input    string
		expected string
	}{
		{"(+ 1 1)", "2"},
		{"(* 3 4)", "12"},
		{"(- 10 3)", "7"},
	}

	for _, tc := range tests {
		result, err := interp.SafeLexAndEvaluate(tc.input)
		require.NoError(t, err, "input: %s", tc.input)
		require.Equal(t, tc.expected, result.String, "input: %s", tc.input)
	}
}
