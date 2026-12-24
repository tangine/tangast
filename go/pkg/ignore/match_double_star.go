//ff:func feature=parse type=util control=iteration dimension=2
//ff:what ** 단계가 경로 단계 0개 이상(끝의 ** 는 1개 이상)을 삼키며 나머지 패턴과 맞는지 판별
//ff:why git 명세: a/** 는 a 안의 모든 것이지 a 자신이 아니다. 원본(denormal)은 a 자신도 맞춰 a/**/ 판정이 git과 달랐다. 재귀는 ** 가 여럿이면 갈래가 폭발하므로 도달 표로 센다
package ignore

// Adapted from github.com/boyter/gocodewalker v1.5.1 go-gitignore (fork of github.com/denormal/go-gitignore), MIT License, Copyright (c) 2016 Denormal Limited.

import (
	"regexp"
	"slices"
)

func matchDoubleStar(parts []string, rest []*regexp.Regexp) bool {
	if len(rest) == 0 {
		return len(parts) > 0
	}
	// reachable[i] means the segments processed so far can consume i parts.
	// The leading ** allows every possible initial prefix.
	reachable := make([]bool, len(parts)+1)
	for i := range reachable {
		reachable[i] = true
	}
	for j, segment := range rest {
		if segment == nil {
			if j == len(rest)-1 {
				return slices.Contains(reachable[:len(parts)], true)
			}
			for i := 1; i <= len(parts); i++ {
				reachable[i] = reachable[i] || reachable[i-1]
			}
			continue
		}
		for i := len(parts); i > 0; i-- {
			reachable[i] = reachable[i-1] && segment.MatchString(parts[i-1])
		}
		reachable[0] = false
	}
	return reachable[len(parts)]
}
