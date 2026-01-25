package game

import (
	"context"
	"time"
)

type Coal int
type MinerInfo struct {
	Class   string        `json:"class"`
	Cost    Coal          `json:"cost"`
	Energy  int           `json:"energy"`
	Income  Coal          `json:"income"`
	TImeGap time.Duration `json:"time_gap"`
}
type BaseMiner struct {
	Class           string
	Cost            Coal
	EnergyPool      int
	IncomeInOneMine Coal
	TimeGap         time.Duration
	IncomeProgress  int
}

func (b BaseMiner) Run(ctx context.Context) <-chan Coal {

}
func (b *BaseMiner) info() MinerInfo {
	return MinerInfo{
		Class:   b.Class,
		Cost:    b.Cost,
		Energy:  b.EnergyPool,
		Income:  b.IncomeInOneMine,
		TImeGap: b.TimeGap,
	}
}

type Miner interface {
	Run(ctx context.Context) <-chan Coal
	info() MinerInfo
}

func NewTinyMiner() *BaseMiner {
	return &BaseMiner{
		Class:           "Tiny",
		Cost:            5,
		EnergyPool:      30,
		IncomeInOneMine: 1,
		TimeGap:         3 * time.Second,
	}
}
func NewMidMiner() *BaseMiner {
	return &BaseMiner{
		Class:           "Mid",
		Cost:            50,
		EnergyPool:      45,
		IncomeInOneMine: 3,
		TimeGap:         2 * time.Second,
	}
}
func NewStrongMiner() *BaseMiner {
	return &BaseMiner{
		Class:           "Strong",
		Cost:            450,
		EnergyPool:      60,
		IncomeInOneMine: 10,
		TimeGap:         1 * time.Second,
		IncomeProgress:  3,
	}
}
