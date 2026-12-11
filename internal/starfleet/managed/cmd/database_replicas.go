package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Replica bounds from the managed spec's create and update inputs.
const (
	minReplicas     = 0
	maxReplicas     = 2
	syncReplicasReq = 2
)

// bindReplicaFlags registers --replicas and --synchronous-replication,
// shared by database create and update.
func bindReplicaFlags(cmd *cobra.Command, replicas *int, sync *bool) {
	f := cmd.Flags()
	f.IntVar(replicas, "replicas", 0, fmt.Sprintf(
		"Replicas beside the primary, each in its own availability "+
			"zone (%d-%d)", minReplicas, maxReplicas))
	f.BoolVar(sync, "synchronous-replication", false, fmt.Sprintf(
		"Make each commit wait for one replica (only with %d replicas)",
		syncReplicasReq))
}

// validateReplicaFlags refuses, with ExitUsage and before credentials
// are resolved, what the spec rules out from the flags alone. create
// accepts --synchronous-replication only alongside --replicas 2;
// update accepts it as true only with 2 replicas, and can check that
// locally only when --replicas is on the same command line.
func validateReplicaFlags(
	cmd *cobra.Command, replicas int, sync, create bool,
) error {
	f := cmd.Flags()
	if f.Changed("replicas") &&
		(replicas < minReplicas || replicas > maxReplicas) {
		return newExitError(fmt.Sprintf(
			"--replicas must be between %d and %d, got %d",
			minReplicas, maxReplicas, replicas), ExitUsage)
	}
	if !f.Changed("synchronous-replication") {
		return nil
	}
	withTwo := f.Changed("replicas") && replicas == syncReplicasReq
	if create && !withTwo {
		return newExitError(fmt.Sprintf(
			"--synchronous-replication is accepted only with "+
				"--replicas %d", syncReplicasReq), ExitUsage)
	}
	if !create && sync && f.Changed("replicas") && !withTwo {
		return newExitError(fmt.Sprintf(
			"--synchronous-replication can be turned on only with "+
				"%d replicas, got --replicas %d", syncReplicasReq,
			replicas), ExitUsage)
	}
	return nil
}
