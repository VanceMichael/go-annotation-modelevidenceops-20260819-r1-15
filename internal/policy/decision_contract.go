package policy

import "modelevidenceops/internal/fault"

type decisionContract struct {
	context Context
	code    string
	denied  bool
	message string
	err     error
}

func newDecisionContract(context Context, code string) *decisionContract {
	return &decisionContract{context: context, code: code}
}
func (contract *decisionContract) RequireTenant() {
	if contract.err != nil {
		return
	}
	if contract.context.TenantID == "" {
		contract.err = fault.New(fault.CodeInvalid, "policy."+contract.code, "tenant is required")
	}
}
func (contract *decisionContract) RejectWhen(condition bool, message string) {
	if contract.err != nil || contract.denied {
		return
	}
	if condition {
		contract.denied = true
		contract.message = message
	}
}
func (contract *decisionContract) Result() (Result, error) {
	if contract.err != nil {
		return Result{}, contract.err
	}
	if contract.denied {
		return deny(contract.code, contract.message), nil
	}
	return allow("request satisfies " + contract.code), nil
}
func (contract *decisionContract) Context() Context { return contract.context }
func (contract *decisionContract) Denied() bool     { return contract.denied }
func (contract *decisionContract) Code() string     { return contract.code }
func (contract *decisionContract) Message() string  { return contract.message }
