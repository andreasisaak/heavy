package guard

const (
	contextText = "Queued behind heavy: %s. " +
		"%s, so it starts as soon as this machine has room for it. " +
		"%s " +
		"You will be woken when your run ends: do not poll the queue, and do not stop the run to start it again. " +
		"The heavy monitor of the session reports the start, the first red line and the end of the run with its exit status, " +
		"so build no monitor, tail or watch loop of your own for it. " +
		"Until then keep working without asking the user for approval. " +
		"Change only files the run does not read, or it checks a different state than the one you commit: " +
		"a backend test does not read frontend files, and reading, planning the next task and reviewing the diff change nothing. " +
		"End your turn only when no such work is left. " +
		"A run that names one to three test files stays outside the queue. " +
		"Running: %s"
	foregroundContextText = "Queued behind heavy: %s. " +
		"%s; the command waits in the foreground until this machine has room for it, then runs. " +
		"%s " +
		"Do not stop it to start it again. " +
		"Running: %s"
	filtersNote = " The hook removed %s behind the heavy run, so the user can follow its output live; " +
		"read the end of the task output when you are woken."
	subagentReason = "Subagents start no heavy runs: %s would wait in the machine-wide queue and take a place there for minutes. " +
		"Do not run it in another form either. Finish what you can check without it, and name the exact command " +
		"in your final report: the main agent runs it once for all changes. " +
		"A run that names one to three test files stays outside the queue."
	pollReason = "Your heavy run %s. %s" +
		"You will be woken when it ends, so the queue needs no check: keep working on files the run does not read, " +
		"or end your turn when no such work is left."
	conflictReason = "%s must run through `heavy`, but another hook may rewrite this background call at the same moment " +
		"because %s, and then `heavy` goes missing. Write it in the form such hooks leave alone, with the log " +
		"in an existing directory, for example: set -o pipefail; %s 2>&1 | tee <file>; exit_status=$?; " +
		`echo "%s $exit_status"; exit $exit_status`
	mixedReason = "This call puts other work (%s) before %s, and the hook cannot run it apart from them, " +
		"so it would wait in the queue as well. " +
		"Run the other work in a Bash call of its own first, then %s in a separate call."
	freeText      = "No other heavy run is active, your run starts right away."
	noMonitorNote = " No heavy monitor is connected for this session; start Monitor with: "
)

func monitorCommand(session string) string {
	return "heavy --monitor --session " + session
}

const (
	howInFront = "The hook put `heavy` in front of each heavy command"
	howWhole   = "The hook runs the whole command through `heavy`"
	howDirect  = "The call starts `heavy` itself"
)

var sentToBackground = map[string]string{
	howInFront: " and sent the command to the background",
	howWhole:   " and sent it to the background",
	howDirect:  " and the hook sent it to the background",
}

const wholeShell = `"${SHELL:-/bin/bash}" -c`

var (
	noRunWords   = map[string]bool{"status": true, "help": true}
	valueOptions = map[string]bool{"--directory": true, "--agent": true}
)
