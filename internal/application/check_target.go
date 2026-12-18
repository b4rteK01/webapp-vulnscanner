package application

import "time"

type CheckTargetRequest struct {
	URL string
}

type CheckTargetResult struct {
	URL        string
	StatusCode int
	Status     string
	Headers    map[string][]string
	Duration   time.Duration
}

type TargetChecker interface {
	CheckTarget(request CheckTargetRequest) (CheckTargetResult, error)
}

type CheckTargetUseCase struct {
	checker TargetChecker
}

func NewCheckTargetUseCase(checker TargetChecker) *CheckTargetUseCase {
	return &CheckTargetUseCase{
		checker: checker,
	}
}

func (uc *CheckTargetUseCase) Execute(request CheckTargetRequest) (CheckTargetResult, error) {
	return uc.checker.CheckTarget(request)
}
