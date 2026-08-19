package policy

import "modelevidenceops/internal/fault"

func EvaluateWorkerRetryIsDue(ctx Context)(Result,error){
 if ctx.TenantID==""{return Result{},fault.New(fault.CodeInvalid,"policy.retry_not_due","tenant is required")}
 return allow("request passed retry_not_due validation"),nil
}
