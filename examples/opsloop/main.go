package main

import (
	"context"
	"fmt"
	"time"

	"github.com/danny-molnar/opscompose/opscompose"
)

// ---- Domain objects (the “worlds” / objects in the diagram) ----

type Intent struct {
	Goal          string
	CostBudgetGBP float64
}

type Plan struct {
	Steps []string
}

type Execution struct {
	Artifact string
	CostGBP  float64
}

type Observation struct {
	ActualCostGBP float64
	Outcome       string
	Timestamp     time.Time
}

type RevisedIntent struct {
	Goal   string
	Lesson string
}

// ---- Steps (morphisms) ----

func PlanFromIntent() opscompose.Step[Intent, Plan] {
	return opscompose.New("plan", func(ctx context.Context, in Intent) (Plan, error) {
		steps := []string{
			"build",
			"test",
			"scan",
			"deploy (simulated)",
		}
		return Plan{Steps: steps}, nil
	})
}

func ExecutePlan() opscompose.Step[Plan, Execution] {
	return opscompose.New("execute", func(ctx context.Context, p Plan) (Execution, error) {
		// A toy “execution”: pretend we produced an artifact and incurred some cost.
		artifact := fmt.Sprintf("artifact-%d", len(p.Steps))
		cost := 1.75 // GBP (simulated)
		return Execution{Artifact: artifact, CostGBP: cost}, nil
	})
}

func ObserveExecution() opscompose.Step[Execution, Observation] {
	return opscompose.New("observe", func(ctx context.Context, e Execution) (Observation, error) {
		outcome := "success"
		return Observation{
			ActualCostGBP: e.CostGBP,
			Outcome:       outcome,
			Timestamp:     time.Now(),
		}, nil
	})
}

func Learn() opscompose.Step[opscompose.Pair[Intent, Observation], RevisedIntent] {
	return opscompose.New("learn", func(ctx context.Context, p opscompose.Pair[Intent, Observation]) (RevisedIntent, error) {
		intent := p.Left
		obs := p.Right

		lesson := "within budget"
		if obs.ActualCostGBP > intent.CostBudgetGBP {
			lesson = fmt.Sprintf("over budget by £%.2f; tighten scope or optimise", obs.ActualCostGBP-intent.CostBudgetGBP)
		}

		return RevisedIntent{
			Goal:   intent.Goal,
			Lesson: fmt.Sprintf("%s (outcome=%s)", lesson, obs.Outcome),
		}, nil
	})
}

func main() {
	ctx := context.Background()

	// Build the “Ops loop”:
	//
	// Intent ──plan──▶ Plan ──execute──▶ Execution ──observe──▶ Observation
	//   │                                                     ▲
	//   └───────────────────────── pair ──────────────────────┘
	//                         (Intent, Observation) ──learn──▶ Intent′
	//
	plan := PlanFromIntent()
	exec := ExecutePlan()
	obs := ObserveExecution()

	intentToObs := opscompose.Then(opscompose.Then(plan, exec), obs)

	// Fanout duplicates the same input into two paths:
	// - Id keeps the original intent
	// - intentToObs produces the observation
	intentAndObs := opscompose.Fanout(opscompose.Id[Intent](), intentToObs)

	opsLoop := opscompose.Then(intentAndObs, Learn())

	start := Intent{
		Goal:          "ship a change safely",
		CostBudgetGBP: 2.00,
	}

	revised, err := opsLoop.Run(ctx, start)
	if err != nil {
		panic(err)
	}

	fmt.Println("Intent :", start.Goal)
	fmt.Println("Intent':", revised.Goal)
	fmt.Println("Lesson :", revised.Lesson)
}
