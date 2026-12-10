// Copyright 2017 Team 254. All Rights Reserved.
// Author: pat@patfairbank.com (Patrick Fairbank)

package game

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

// OuroCup rules: fuel 1 point, parking 3 points per robot, Energize RP = 30 auto fuel, Supercharge RP = 75 total fuel,
// Parking RP = all three robots parked.
func TestScoreOuroCupPoints(t *testing.T) {
	score := Score{
		Hub: Hub{
			WonAuto:     true,
			ShiftCounts: [ShiftCount]int{10, 0, 5, 5, 5, 5, 0, 0},
		},
		AutoTowerStatuses:    [3]TowerStatus{TowerLevel3, TowerLevel3, TowerNone}, // no auto tower points exist
		EndgameTowerStatuses: [3]TowerStatus{TowerLevel1, TowerNone, TowerLevel2},
	}
	summary := score.Summarize(&Score{})
	assert.Equal(t, 10, summary.AutoFuelPoints)
	assert.Equal(t, 0, summary.AutoTowerPoints)
	assert.Equal(t, 6, summary.TeleopTowerPoints) // two parked robots
	assert.Equal(t, summary.AutoFuelPoints+summary.TeleopFuelPoints+6, summary.MatchPoints)
	assert.Equal(t, SuperchargedBonusThreshold, summary.NumFuelGoal)
	assert.False(t, summary.TraversalBonusRankingPoint)
}

func TestScoreEnergizeIsAutoFuelOnly(t *testing.T) {
	original := EnergizedBonusThreshold
	defer func() { EnergizedBonusThreshold = original }()
	EnergizedBonusThreshold = 30
	for _, tc := range []struct {
		name     string
		counts   [ShiftCount]int
		expected bool
	}{
		{"29 auto", [ShiftCount]int{29, 0, 40}, false},
		{"30 auto", [ShiftCount]int{30}, true},
		{"30 total but only 10 in auto", [ShiftCount]int{10, 0, 10, 10, 10}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			summary := (&Score{Hub: Hub{ShiftCounts: tc.counts}}).Summarize(&Score{})
			assert.Equal(t, tc.expected, summary.EnergizedBonusRankingPoint)
		})
	}
}

func TestScoreSuperchargeIsTotalFuel(t *testing.T) {
	original := SuperchargedBonusThreshold
	defer func() { SuperchargedBonusThreshold = original }()
	SuperchargedBonusThreshold = 75
	low := (&Score{Hub: Hub{WonAuto: false, ShiftCounts: [ShiftCount]int{0, 25, 24, 0, 25}}}).Summarize(&Score{})
	assert.Equal(t, 74, low.NumFuel)
	assert.False(t, low.SuperchargedBonusRankingPoint)
	high := (&Score{Hub: Hub{WonAuto: false, ShiftCounts: [ShiftCount]int{0, 25, 25, 0, 25}}}).Summarize(&Score{})
	assert.Equal(t, 75, high.NumFuel)
	assert.True(t, high.SuperchargedBonusRankingPoint)
	assert.False(t, high.EnergizedBonusRankingPoint)
}

func TestScoreParkingRankingPoint(t *testing.T) {
	two := (&Score{EndgameTowerStatuses: [3]TowerStatus{TowerLevel1, TowerLevel1, TowerNone}}).Summarize(&Score{})
	assert.False(t, two.TraversalBonusRankingPoint)
	assert.Equal(t, 6, two.Score)
	three := (&Score{EndgameTowerStatuses: [3]TowerStatus{TowerLevel1, TowerLevel1, TowerLevel1}}).Summarize(&Score{})
	assert.True(t, three.TraversalBonusRankingPoint)
	assert.Equal(t, 9, three.Score)
	assert.Equal(t, 1, three.BonusRankingPoints)
}

func TestScoreWinIsThreeRankingPoints(t *testing.T) {
	assert.Equal(t, 3, GetWinRankingPoints())
}

func TestScoreG206RemovesBonusRankingPoints(t *testing.T) {
	score := Score{
		Hub:                  Hub{ShiftCounts: [ShiftCount]int{30}},
		EndgameTowerStatuses: [3]TowerStatus{TowerLevel1, TowerLevel1, TowerLevel1},
		Fouls:                []Foul{{FoulId: 1, RuleId: 1}},
	}
	summary := score.Summarize(&Score{})
	assert.Equal(t, 0, summary.BonusRankingPoints)
}

func TestScorePlayoffDq(t *testing.T) {
	score := Score{Hub: Hub{ShiftCounts: [ShiftCount]int{30}}, PlayoffDq: true}
	assert.Equal(t, 0, score.Summarize(&Score{}).Score)
}

func TestScoreEquals(t *testing.T) {
	score1 := TestScore1()
	score2 := TestScore1()
	assert.True(t, score1.Equals(score2))
	assert.True(t, score2.Equals(score1))

	score3 := TestScore2()
	assert.False(t, score1.Equals(score3))
	assert.False(t, score3.Equals(score1))

	score2 = TestScore1()
	score2.AutoTowerStatuses[0] = TowerLevel1
	assert.False(t, score1.Equals(score2))
	assert.False(t, score2.Equals(score1))

	score2 = TestScore1()
	score2.Hub.WonAuto = true
	assert.False(t, score1.Equals(score2))
	assert.False(t, score2.Equals(score1))

	score2 = TestScore1()
	score2.Hub.ShiftCounts[Shift3]++
	assert.False(t, score1.Equals(score2))
	assert.False(t, score2.Equals(score1))

	score2 = TestScore1()
	score2.EndgameTowerStatuses[1] = TowerLevel3
	assert.False(t, score1.Equals(score2))
	assert.False(t, score2.Equals(score1))

	score2 = TestScore1()
	score2.Fouls = []Foul{}
	assert.False(t, score1.Equals(score2))
	assert.False(t, score2.Equals(score1))

	score2 = TestScore1()
	score2.Fouls[0].IsMajor = false
	assert.False(t, score1.Equals(score2))
	assert.False(t, score2.Equals(score1))

	score2 = TestScore1()
	score2.Fouls[0].TeamId++
	assert.False(t, score1.Equals(score2))
	assert.False(t, score2.Equals(score1))

	score2 = TestScore1()
	score2.Fouls[0].RuleId = 1
	assert.False(t, score1.Equals(score2))
	assert.False(t, score2.Equals(score1))

	score2 = TestScore1()
	score2.PlayoffDq = !score2.PlayoffDq
	assert.False(t, score1.Equals(score2))
	assert.False(t, score2.Equals(score1))
}
