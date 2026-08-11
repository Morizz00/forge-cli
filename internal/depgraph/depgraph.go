// Package depgraph orders services by their declared depends_on edges —
// the data behind `forge graph` and startup ordering in `forge up`.
package depgraph

import (
	"sort"
	"strings"

	"github.com/Morizz00/forge-cli/internal/config"
)

// TopoSort returns service names ordered so each service comes after the
// services (by name, case-insensitive) it depends_on — edges pointing at
// infrastructure dependencies rather than other services are ignored,
// since infra isn't started by `forge up`. If depends_on forms a cycle,
// the cyclic remainder is appended alphabetically and ok is false.
func TopoSort(services map[string]config.Service) (order []string, ok bool) {
	names := make([]string, 0, len(services))
	for n := range services {
		names = append(names, n)
	}
	sort.Strings(names)

	byLower := make(map[string]string, len(names))
	for _, n := range names {
		byLower[strings.ToLower(n)] = n
	}

	indegree := make(map[string]int, len(names))
	dependents := make(map[string][]string, len(names))
	for _, n := range names {
		for _, dep := range services[n].DependsOn {
			depName, isService := byLower[strings.ToLower(dep)]
			if !isService || depName == n {
				continue
			}
			dependents[depName] = append(dependents[depName], n)
			indegree[n]++
		}
	}

	var queue []string
	for _, n := range names {
		if indegree[n] == 0 {
			queue = append(queue, n)
		}
	}
	sort.Strings(queue)

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		order = append(order, cur)

		var freed []string
		for _, dependent := range dependents[cur] {
			indegree[dependent]--
			if indegree[dependent] == 0 {
				freed = append(freed, dependent)
			}
		}
		sort.Strings(freed)
		queue = append(queue, freed...)
		sort.Strings(queue)
	}

	if len(order) == len(names) {
		return order, true
	}

	seen := make(map[string]bool, len(order))
	for _, n := range order {
		seen[n] = true
	}
	for _, n := range names {
		if !seen[n] {
			order = append(order, n)
		}
	}
	return order, false
}
