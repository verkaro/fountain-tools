package graph

import (
	"fmt"
	"github.com/verkaro/fountain-tools/fountain"
	"hash/fnv"
	"sort"
	"strings"
)

// Edge represents a co-presence relationship between two actors.
type Edge struct {
	A, B string
}

// CoPresenceGraph is an adjacency list of co-presence edges.
type CoPresenceGraph struct {
	Actors map[string]bool
	Edges  []Edge
	// Adj[A][B] = true iff A and B share at least one scene.
	Adj map[string]map[string]bool
}

// BuildGraph constructs the co-presence graph from a parsed script.
func BuildGraph(script *fountain.Script) *CoPresenceGraph {
	g := &CoPresenceGraph{
		Actors: make(map[string]bool),
		Adj:    make(map[string]map[string]bool),
	}

	for _, scene := range script.Scenes {
		chars := scene.Speakers()
		for _, c := range chars {
			g.Actors[c] = true
		}
		for i := 0; i < len(chars); i++ {
			for j := i + 1; j < len(chars); j++ {
				a, b := chars[i], chars[j]
				if g.Adj[a] == nil {
					g.Adj[a] = make(map[string]bool)
				}
				if g.Adj[b] == nil {
					g.Adj[b] = make(map[string]bool)
				}
				g.Adj[a][b] = true
				g.Adj[b][a] = true
			}
		}
	}

	seen := make(map[string]bool)
	for a, neighbors := range g.Adj {
		for b := range neighbors {
			key := a + "\x00" + b
			rkey := b + "\x00" + a
			if !seen[key] && !seen[rkey] {
				seen[key] = true
				g.Edges = append(g.Edges, Edge{A: a, B: b})
			}
		}
	}
	sort.Slice(g.Edges, func(i, j int) bool {
		if g.Edges[i].A != g.Edges[j].A {
			return g.Edges[i].A < g.Edges[j].A
		}
		return g.Edges[i].B < g.Edges[j].B
	})

	return g
}

// ActorWeight records an actor's scene count and whether they are a principal.
type ActorWeight struct {
	Name        string
	SceneCount  int
	IsPrincipal bool
}

// SceneTask is a single scene that maps to one TJP task.
type SceneTask struct {
	ID        string // TJP task identifier, e.g. "block_edward_will_s003"
	Label     string // Human-readable label, e.g. "Sc.3 INT. BLOOM FRONT HALL - NIGHT"
	Scene     *fountain.Scene
	Actors    map[string]bool // actors in this specific scene
	DependsOn string          // base task ID this depends on (empty if none)
}

// Block is a recording block: one or more scenes sharing the same principal signature.
type Block struct {
	ID         string          // e.g. "block_edward_will"
	Label      string          // e.g. "EDWARD + WILL"
	Signature  string          // principal signature, e.g. "EDWARD|WILL" (empty for solo)
	Principals []string        // sorted principal names
	AllActors  map[string]bool // union of all actors across all scenes in this block
	Tasks      []*SceneTask    // one per scene, sorted by scene number
}

// taskRef is used internally to track principal task positions.
type taskRef struct {
	sceneNum int
	taskID   string
}

// ClusterBlocks groups scenes into recording blocks using a principal-anchored algorithm.
// principalScenes is the minimum scene count for an actor to qualify as a principal.
//
// Principal blocks are sorted by first scene number.
// Solo blocks (empty signature) appear last; each solo task independently depends on
// the nearest prior principal task by scene number.
func ClusterBlocks(script *fountain.Script, principalScenes int) ([]Block, []ActorWeight) {
	// Step 1: Count scene appearances per actor, mark principals.
	counts := make(map[string]int)
	for _, scene := range script.Scenes {
		for _, actor := range scene.Speakers() {
			counts[actor]++
		}
	}
	isPrincipal := make(map[string]bool)
	weights := make([]ActorWeight, 0, len(counts))
	for name, count := range counts {
		p := count >= principalScenes
		if p {
			isPrincipal[name] = true
		}
		weights = append(weights, ActorWeight{Name: name, SceneCount: count, IsPrincipal: p})
	}
	sort.Slice(weights, func(i, j int) bool {
		if weights[i].SceneCount != weights[j].SceneCount {
			return weights[i].SceneCount > weights[j].SceneCount
		}
		return weights[i].Name < weights[j].Name
	})

	// Step 2 & 3: Compute principal signature per scene, group scenes by signature.
	type sigEntry struct {
		scenes []*fountain.Scene
	}
	sigMap := make(map[string]*sigEntry)

	for _, scene := range script.Scenes {
		if len(scene.Speeches) == 0 {
			continue
		}
		var principals []string
		for _, actor := range scene.Speakers() {
			if isPrincipal[actor] {
				principals = append(principals, actor)
			}
		}
		sort.Strings(principals)
		sig := strings.Join(principals, "|")

		if sigMap[sig] == nil {
			sigMap[sig] = &sigEntry{}
		}
		sigMap[sig].scenes = append(sigMap[sig].scenes, scene)
	}

	// Step 4: Sort scenes within each group, determine first scene number.
	type sigGroup struct {
		sig    string
		scenes []*fountain.Scene
		first  int
	}
	var groups []sigGroup
	for sig, entry := range sigMap {
		sort.Slice(entry.scenes, func(i, j int) bool {
			return entry.scenes[i].Number < entry.scenes[j].Number
		})
		groups = append(groups, sigGroup{
			sig:    sig,
			scenes: entry.scenes,
			first:  entry.scenes[0].Number,
		})
	}

	// Sort: principal groups by first scene number; empty-signature group last.
	sort.Slice(groups, func(i, j int) bool {
		iSolo := groups[i].sig == ""
		jSolo := groups[j].sig == ""
		if iSolo != jSolo {
			return !iSolo
		}
		return groups[i].first < groups[j].first
	})

	// Separate principal groups from the solo group.
	var principalGroups []sigGroup
	var soloGroup *sigGroup
	for i := range groups {
		if groups[i].sig == "" {
			soloGroup = &groups[i]
		} else {
			principalGroups = append(principalGroups, groups[i])
		}
	}

	// Phase 1: Build principal blocks, tracking all principal task refs.
	var blocks []Block
	var principalTaskRefs []taskRef
	var lastTaskID string // last principal task ID (for cross-block chain)

	for _, grp := range principalGroups {
		principalNames := strings.Split(grp.sig, "|")
		slugs := make([]string, len(principalNames))
		for i, p := range principalNames {
			slugs[i] = actorSlug(p)
		}
		blockID := "block_" + strings.Join(slugs, "_")
		if len(blockID) > 60 {
			h := shortHash(blockID)
			blockID = blockID[:53] + "_" + h
		}
		blockLabel := strings.Join(principalNames, " + ")

		allActors := make(map[string]bool)
		var tasks []*SceneTask
		var prevTaskID string

		for _, scene := range grp.scenes {
			for _, a := range scene.Speakers() {
				allActors[a] = true
			}

			taskID := fmt.Sprintf("%s_s%03d", blockID, scene.Number)

			var label string
			if scene.Number == 0 {
				label = "PRE-SCENE"
			} else {
				label = fmt.Sprintf("Sc.%d %s", scene.Number, scene.Header)
			}

			var dependsOn string
			if prevTaskID != "" {
				dependsOn = prevTaskID
			} else if lastTaskID != "" {
				dependsOn = lastTaskID
			}

			actors := make(map[string]bool)
			for _, a := range scene.Speakers() {
				actors[a] = true
			}

			task := &SceneTask{
				ID:        taskID,
				Label:     label,
				Scene:     scene,
				Actors:    actors,
				DependsOn: dependsOn,
			}
			tasks = append(tasks, task)
			principalTaskRefs = append(principalTaskRefs, taskRef{scene.Number, taskID})
			prevTaskID = taskID
		}

		lastTaskID = prevTaskID

		blocks = append(blocks, Block{
			ID:         blockID,
			Label:      blockLabel,
			Signature:  grp.sig,
			Principals: principalNames,
			AllActors:  allActors,
			Tasks:      tasks,
		})
	}

	// Sort principal task refs by scene number for nearest-prior lookup.
	sort.Slice(principalTaskRefs, func(i, j int) bool {
		return principalTaskRefs[i].sceneNum < principalTaskRefs[j].sceneNum
	})

	// Phase 2: Build solo block. Each solo task independently depends on the
	// nearest prior principal task by scene number (not chained to each other).
	if soloGroup != nil {
		allActors := make(map[string]bool)
		var soloTasks []*SceneTask

		for _, scene := range soloGroup.scenes {
			for _, a := range scene.Speakers() {
				allActors[a] = true
			}

			var taskID string
			sceneActors := scene.Speakers()
			if len(sceneActors) == 1 {
				taskID = fmt.Sprintf("scene_solo_%s_s%03d", actorSlug(sceneActors[0]), scene.Number)
			} else {
				taskID = fmt.Sprintf("scene_solo_s%03d", scene.Number)
			}

			var label string
			if scene.Number == 0 {
				label = "PRE-SCENE"
			} else {
				label = fmt.Sprintf("Sc.%d %s", scene.Number, scene.Header)
			}

			// Find nearest prior principal task (largest scene number < solo scene number).
			dependsOn := ""
			for j := len(principalTaskRefs) - 1; j >= 0; j-- {
				if principalTaskRefs[j].sceneNum < scene.Number {
					dependsOn = principalTaskRefs[j].taskID
					break
				}
			}

			actors := make(map[string]bool)
			for _, a := range scene.Speakers() {
				actors[a] = true
			}

			soloTasks = append(soloTasks, &SceneTask{
				ID:        taskID,
				Label:     label,
				Scene:     scene,
				Actors:    actors,
				DependsOn: dependsOn,
			})
		}

		blocks = append(blocks, Block{
			ID:        "scene_solo",
			Label:     "Solo Supporting Scenes",
			Signature: "",
			AllActors: allActors,
			Tasks:     soloTasks,
		})
	}

	return blocks, weights
}

// shortHash returns a 6-character hex hash of s (for ID truncation).
func shortHash(s string) string {
	h := fnv.New32a()
	h.Write([]byte(s))
	return fmt.Sprintf("%06x", h.Sum32()%(1<<24))
}

// actorSlug converts an actor name to a lowercase underscore identifier.
func actorSlug(name string) string {
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "_")
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
