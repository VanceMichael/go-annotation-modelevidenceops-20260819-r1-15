package policy

func EvaluateWorkerRetryIsDue(ctx Context) (Result, error) {
	contract := newDecisionContract(ctx, "retry_not_due")
	contract.RequireTenant()
	contract.RejectWhen(ctx.Attempts >= ctx.MaxAttempts || ctx.Now.Before(ctx.Deadline), "retry_not_due precondition failed")
	return contract.Result()
}
