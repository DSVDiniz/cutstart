// Copyright (C) 2026  Davi Silva Valério Diniz <davi.diniz101@gmail.com>
//
// This program is free software; you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation; either version 2 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License along
// with this program; if not, see <https://www.gnu.org/licenses/>.

// ScoreFuzzy implements VS Code's fuzzy scoring algorithm from fuzzyScorer.ts.
package main

import (
	"math"
	"slices"
	"strings"
	"unicode"
)

// FuzzyScore represents [score, positions]
type FuzzyScore struct {
	Score     int
	Positions []int
}

var NO_SCORE = FuzzyScore{Score: 0, Positions: nil}

func ScoreFuzzy(target, query, queryLower string, allowNonContiguousMatches bool) FuzzyScore {
	if len(target) == 0 || len(query) == 0 {
		return NO_SCORE
	}

	targetLength := len(target)
	queryLength := len(query)

	if targetLength < queryLength {
		return NO_SCORE
	}

	targetLower := strings.ToLower(target)
	return doScoreFuzzy(
		query,
		queryLower,
		queryLength,
		target,
		targetLower,
		targetLength,
		allowNonContiguousMatches)
}

func doScoreFuzzy(
	query,
	queryLower string,
	queryLength int,
	target,
	targetLower string,
	targetLength int,
	allowNonContiguousMatches bool,
) FuzzyScore {
	scores := make([]int, queryLength*targetLength)
	matches := make([]int, queryLength*targetLength)

	for queryIndex := 0; queryIndex < queryLength; queryIndex++ {
		queryIndexOffset := queryIndex * targetLength
		queryIndexPreviousOffset := queryIndexOffset - targetLength

		queryIndexGtNull := queryIndex > 0

		queryCharAtIndex := query[queryIndex]
		queryLowerCharAtIndex := queryLower[queryIndex]

		for targetIndex := 0; targetIndex < targetLength; targetIndex++ {
			targetIndexGtNull := targetIndex > 0

			currentIndex := queryIndexOffset + targetIndex
			leftIndex := currentIndex - 1
			diagIndex := queryIndexPreviousOffset + targetIndex - 1

			leftScore := 0
			if targetIndexGtNull {
				leftScore = scores[leftIndex]
			}

			diagScore := 0
			if queryIndexGtNull && targetIndexGtNull {
				diagScore = scores[diagIndex]
			}

			matchesSequenceLength := 0
			if queryIndexGtNull && targetIndexGtNull {
				matchesSequenceLength = matches[diagIndex]
			}

			var score int
			if diagScore == 0 && queryIndexGtNull {
				score = 0
			} else {
				score = computeCharScore(queryCharAtIndex,
					queryLowerCharAtIndex,
					target,
					targetLower,
					targetIndex,
					matchesSequenceLength)
			}

			isValidScore := score > 0 && (diagScore+score >= leftScore)
			if isValidScore && (allowNonContiguousMatches ||
				queryIndexGtNull ||
				strings.HasPrefix(targetLower[targetIndex:], queryLower)) {
				matches[currentIndex] = matchesSequenceLength + 1
				scores[currentIndex] = diagScore + score
			} else {
				matches[currentIndex] = 0
				scores[currentIndex] = leftScore
			}
		}
	}

	// Restore positions (bottom right to top left)
	positions := make([]int, 0, queryLength)
	queryIndex := queryLength - 1
	targetIndex := targetLength - 1
	for queryIndex >= 0 && targetIndex >= 0 {
		currentIndex := queryIndex*targetLength + targetIndex
		match := matches[currentIndex]
		if match == 0 {
			targetIndex--
		} else {
			positions = append(positions, targetIndex)
			queryIndex--
			targetIndex--
		}
	}

	finalScore := scores[queryLength*targetLength-1]
	if finalScore == 0 {
		return NO_SCORE
	}

	// Reverse positions so they are ascending
	slices.Reverse(positions)

	return FuzzyScore{
		Score:     finalScore,
		Positions: positions,
	}
}

func computeCharScore(
	queryChar,
	queryLowerChar byte,
	target,
	targetLower string,
	targetIndex,
	matchesSequenceLength int,
) int {
	if !considerAsEqual(queryLowerChar, targetLower[targetIndex]) {
		return 0
	}

	score := 1 // Character match bonus

	// Consecutive match bonus
	if matchesSequenceLength > 0 {
		firstSeq := min(matchesSequenceLength, 3)
		restSeq := max(0, matchesSequenceLength-3)
		score += (firstSeq * 6) + (restSeq * 3)
	}

	// Same case bonus
	if queryChar == target[targetIndex] {
		score += 1
	}

	// Start of word / separator bonus
	if targetIndex == 0 {
		score += 8
	} else {
		separatorBonus := scoreSeparatorAtPos(target[targetIndex-1])
		if separatorBonus > 0 {
			score += separatorBonus
		} else if isUpperChar(target[targetIndex]) && matchesSequenceLength == 0 {
			score += 2
		}
	}

	return score
}

func considerAsEqual(a, b byte) bool {
	if a == b {
		return true
	}
	if (a == '/' || a == '\\') && (b == '/' || b == '\\') {
		return true
	}
	return false
}

func scoreSeparatorAtPos(ch byte) int {
	switch ch {
	case '/', '\\':
		return 5
	case '_', '-', '.', ' ', '\'', '"', ':':
		return 4
	default:
		return 0
	}
}

func isUpperChar(ch byte) bool {
	return ch >= 'A' && ch <= 'Z'
}

type PreparedQueryPiece struct {
	Original              string
	Normalized            string
	NormalizedLowercase   string
	ExpectContiguousMatch bool
}

type PreparedQuery struct {
	Original              string
	Normalized            string
	NormalizedLowercase   string
	Values                []PreparedQueryPiece
	ContainsPathSeparator bool
	ExpectContiguousMatch bool
}

func PrepareQuery(query string) PreparedQuery {
	original := query
	pathNormalized := strings.ReplaceAll(original, "\\", "/")
	containsPathSeparator := strings.Contains(pathNormalized, "/")
	expectExact := strings.HasPrefix(original, "\"")
	expectExact = expectExact && strings.HasSuffix(original, "\"")
	expectExact = expectExact && len(original) >= 2

	normalizePiece := func(s string) (norm string, normLower string) {
		p := strings.ReplaceAll(s, "\\", "/")
		var b strings.Builder
		for _, r := range p {
			if r != '*' && r != '…' && !unicode.IsSpace(r) && r != '"' {
				b.WriteRune(r)
			}
		}
		res := b.String()
		res = strings.TrimSuffix(res, "#")
		return res, strings.ToLower(res)
	}

	norm, normLower := normalizePiece(original)

	var values []PreparedQueryPiece
	split := strings.Split(original, " ")
	if len(split) > 1 {
		for _, part := range split {
			pieceExact := strings.HasPrefix(part, "\"")
			pieceExact = pieceExact && strings.HasSuffix(part, "\"")
			pieceExact = pieceExact && len(part) >= 2
			pNorm, pNormLower := normalizePiece(part)
			if len(pNorm) > 0 {
				values = append(values, PreparedQueryPiece{
					Original:              part,
					Normalized:            pNorm,
					NormalizedLowercase:   pNormLower,
					ExpectContiguousMatch: pieceExact,
				})
			}
		}
	}

	return PreparedQuery{
		Original:              original,
		Normalized:            norm,
		NormalizedLowercase:   normLower,
		Values:                values,
		ContainsPathSeparator: containsPathSeparator,
		ExpectContiguousMatch: expectExact,
	}
}

const (
	PATH_IDENTITY_SCORE          = 1 << 18
	LABEL_PREFIX_SCORE_THRESHOLD = 1 << 17
	LABEL_SCORE_THRESHOLD        = 1 << 16
)

type ItemScore struct {
	Score int
}

func ScoreItemFuzzy(label, path string, query PreparedQuery, allowNonContiguous bool) ItemScore {
	if len(query.Normalized) == 0 || (len(label) == 0 && len(path) == 0) {
		return ItemScore{Score: 0}
	}

	// Exact path match
	if len(path) > 0 && query.Original == path {
		return ItemScore{Score: PATH_IDENTITY_SCORE}
	}

	if len(query.Values) > 1 {
		totalScore := 0
		for _, piece := range query.Values {
			subQuery := PreparedQuery{
				Original:              piece.Original,
				Normalized:            piece.Normalized,
				NormalizedLowercase:   piece.NormalizedLowercase,
				ExpectContiguousMatch: piece.ExpectContiguousMatch,
			}
			sc := scoreItemFuzzySingle(label, path, subQuery, allowNonContiguous)
			if sc.Score == 0 {
				return ItemScore{Score: 0}
			}
			totalScore += sc.Score
		}
		return ItemScore{Score: totalScore}
	}

	return scoreItemFuzzySingle(label, path, query, allowNonContiguous)
}

func scoreItemFuzzySingle(label, path string, query PreparedQuery, allowNonContiguous bool) ItemScore {
	allowNonContiguousMatch := allowNonContiguous && !query.ExpectContiguousMatch
	preferLabelMatches := len(path) == 0 || !query.ContainsPathSeparator

	if preferLabelMatches && len(label) > 0 {
		labelScore := ScoreFuzzy(label,
			query.Normalized,
			query.NormalizedLowercase,
			allowNonContiguousMatch)
		if labelScore.Score > 0 {
			var baseScore int
			if strings.HasPrefix(strings.ToLower(label), query.NormalizedLowercase) {
				baseScore = LABEL_PREFIX_SCORE_THRESHOLD
				prefixLengthBoost := int(math.Round((float64(len(query.Normalized)) / float64(len(label))) * 100))
				baseScore += prefixLengthBoost
			} else {
				baseScore = LABEL_SCORE_THRESHOLD
			}
			return ItemScore{Score: baseScore + labelScore.Score}
		}
	}

	// Score on full path if present
	if len(path) > 0 {
		pathScore := ScoreFuzzy(path,
			query.Normalized,
			query.NormalizedLowercase,
			allowNonContiguousMatch)
		if pathScore.Score > 0 {
			return ItemScore{Score: pathScore.Score}
		}
	}

	return ItemScore{Score: 0}
}
