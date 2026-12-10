// Copyright 2023 Team 254. All Rights Reserved.
// Author: pat@patfairbank.com (Patrick Fairbank)
//
// Model representing the instantaneous score of a match.

package game

type Score struct {
	AutoTowerStatuses    [3]TowerStatus
	Hub                  Hub
	EndgameTowerStatuses [3]TowerStatus
	Fouls                []Foul
	PlayoffDq            bool
}

// Game-specific settings that can be changed via the settings.
var EnergizedBonusThreshold = 100
var SuperchargedBonusThreshold = 360
var TraversalBonusThreshold = 50 // unused by the OuroCup rules except that non-zero means a win is worth 3 RP

// Points for each robot parked completely inside its parking lines.
const ParkingPointsPerRobot = 3

// Represents the state of a robot on the Tower, at the end of auto or teleop.
type TowerStatus int

const (
	TowerNone TowerStatus = iota
	TowerLevel1
	TowerLevel2
	TowerLevel3
)

// Summarize calculates and returns the summary fields used for ranking and display.
func (score *Score) Summarize(opponentScore *Score) *ScoreSummary {
	summary := new(ScoreSummary)
	summary.PlayoffDq = score.PlayoffDq

	// Leave the score at zero if the alliance was disqualified.
	if score.PlayoffDq {
		return summary
	}

	// OuroCup rules (talos-shop patch): fuel is 1 point; there is no tower. The Tower statuses are reused as "parked"
	// markers: a robot parked completely inside its lines (any status other than None) is worth 3 points, so the
	// scorers press Level 1 for a parked robot. Auto tower points do not exist.
	summary.AutoFuelPoints = score.Hub.GetShiftCount(ShiftAuto, true)
	summary.NumFuel += summary.AutoFuelPoints
	summary.TeleopFuelPoints = score.Hub.GetTeleopActiveFuelCount()
	summary.NumFuelPostMatch = score.Hub.GetShiftCount(ShiftPostMatch, true)
	summary.NumFuel += summary.TeleopFuelPoints
	numParked := 0
	for _, status := range score.EndgameTowerStatuses {
		if status != TowerNone {
			numParked++
		}
	}
	summary.TeleopTowerPoints = ParkingPointsPerRobot * numParked

	summary.MatchPoints = summary.AutoFuelPoints + summary.TeleopFuelPoints + summary.TeleopTowerPoints
	summary.PostMatchPoints = summary.TeleopTowerPoints + summary.NumFuelPostMatch

	// Calculate penalty points.
	for _, foul := range opponentScore.Fouls {
		summary.FoulPoints += foul.PointValue()
		// Store the number of major fouls since it is used to break ties in playoffs.
		if foul.IsMajor {
			summary.NumOpponentMajorFouls++
		}
	}

	summary.Score = summary.MatchPoints + summary.FoulPoints

	// Energize RP: at least EnergizedBonusThreshold (30) valid fuel scored by the alliance in the autonomous period.
	// Supercharge RP: at least SuperchargedBonusThreshold (75) valid fuel scored by the alliance in the whole match.
	// The fuel progress bar on the displays shows the whole-match goal.
	summary.NumFuelGoal = SuperchargedBonusThreshold
	summary.EnergizedBonusRankingPoint = summary.AutoFuelPoints >= EnergizedBonusThreshold
	summary.SuperchargedBonusRankingPoint = summary.NumFuel >= SuperchargedBonusThreshold

	// Parking RP (the Traversal slot): all three robots parked.
	summary.TraversalBonusRankingPoint = numParked >= 3

	// Check for G206 violation.
	for _, foul := range score.Fouls {
		if foul.Rule() != nil && foul.Rule().RuleNumber == "G206" {
			summary.EnergizedBonusRankingPoint = false
			summary.SuperchargedBonusRankingPoint = false
			summary.TraversalBonusRankingPoint = false
			break
		}
	}

	// Add up the bonus ranking points.
	if summary.EnergizedBonusRankingPoint {
		summary.BonusRankingPoints++
	}
	if summary.SuperchargedBonusRankingPoint {
		summary.BonusRankingPoints++
	}
	if summary.TraversalBonusRankingPoint {
		summary.BonusRankingPoints++
	}

	return summary
}

// Equals returns true if and only if all fields of the two scores are equal.
func (score *Score) Equals(other *Score) bool {
	if score.AutoTowerStatuses != other.AutoTowerStatuses ||
		score.Hub != other.Hub ||
		score.EndgameTowerStatuses != other.EndgameTowerStatuses ||
		score.PlayoffDq != other.PlayoffDq ||
		len(score.Fouls) != len(other.Fouls) {
		return false
	}

	for i, foul := range score.Fouls {
		if foul != other.Fouls[i] {
			return false
		}
	}

	return true
}
