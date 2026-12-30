package pool

// WeightRow is one weight of a reviewer: what it means and the model each agent tool maps it to.
type WeightRow struct {
	Weight string
	Means  string
	Models []WeightModel
}

// WeightModel is the model one agent tool runs a reader at, for a weight.
type WeightModel struct {
	Tool  string
	Model string
}

// Weights is the one table of weights, light to heavy. The review skill, roles man and
// roles weights name it; a reviewer is WeightStandard when neither its file nor a setting says another.
var Weights = []WeightRow{
	{WeightLight, "the smallest model the agent can pick", []WeightModel{{"Claude", "Haiku"}}},
	{WeightStandard, "the middle one; what a reviewer with no weight gets", []WeightModel{{"Claude", "Sonnet"}}},
	{WeightHeavy, "the largest model the agent can pick", []WeightModel{{"Claude", "Opus"}}},
}
