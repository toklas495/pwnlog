package cli

type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }
