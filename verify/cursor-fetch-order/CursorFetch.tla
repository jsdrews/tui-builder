---------------------------- MODULE CursorFetch ----------------------------
(***************************************************************************)
(* Cursor-driven fetches in internal/screen: a component with `on_cursor:` *)
(* (or `on_input:`) re-fetches its source every time its driver's cursor   *)
(* moves or a bound input is committed, and shows whatever comes back.     *)
(*                                                                         *)
(* Promise checked: once every fetch has answered, a pane whose newest     *)
(* fetch succeeded shows the data for the CURRENT cursor and input, not    *)
(* for some row the user already moved off.                               *)
(*                                                                         *)
(* Code map (sync commit in the skill's SKILL.md):                         *)
(*   MoveCursor   handleCursorChange -> startCursorFetch  (screen.go)      *)
(*   CommitInput  commitInput -> startCursorFetch          (inputs.go)     *)
(*   Init's fetch the driver's first RowFocusedMsg / SelectedChangedMsg,   *)
(*                or OnEnter's loop for a driver-less binding (screen.go)  *)
(*   Complete     the tea.Cmd goroutine startCursorFetch returns:          *)
(*                ParamCache.FetchOrLoad (paramcache.go), hit or load,     *)
(*                then `return cursorFetchMsg{...}`                        *)
(*   Deliver      Update's `case cursorFetchMsg:` -> applyCursorFetch      *)
(*                                                                         *)
(* Atomicity matches the code: Update runs on one goroutine, so each of    *)
(* MoveCursor / CommitInput / Deliver is one step. The params are          *)
(* computed inside startCursorFetch on the Update goroutine, so they are   *)
(* captured at dispatch, not when the goroutine runs. Fetch goroutines     *)
(* run concurrently and may finish in any order; Bubble Tea's message      *)
(* channel then hands their replies to Update in the order they finished.  *)
(***************************************************************************)
EXTENDS Naturals, Sequences, FiniteSets, TLC

CONSTANTS
    Rows,      \* driver rows the cursor can sit on
    Inputs,    \* committed values of a bound `input` component
    MaxMoves,  \* bound on user actions (cursor moves + input commits)
    Guarded    \* FALSE = the code at the sync commit.
               \* TRUE  = a candidate fix, NOT the current code: each reply
               \*         carries its dispatch number, and applyCursorFetch
               \*         drops a reply older than the last one it applied.

VARIABLES
    cursor,    \* m.cursorState[driver]
    input,     \* m.inputs[name]
    seq,       \* fetches dispatched so far (only the Guarded fix keeps this)
    running,   \* fetch goroutines that have not returned yet
    mailbox,   \* replies waiting for Update, in the order they finished
    pane,      \* what the target component shows: the params of the data
               \* ApplyData last put there, or <<>> before any
    applied,   \* dispatch number of the reply on the pane (Guarded only)
    outcome,   \* per dispatch number: "pending" | "ok" | "err"
    moves

vars == <<cursor, input, seq, running, mailbox, pane, applied, outcome, moves>>

Params == Rows \X Inputs
Req    == [id : Nat, params : Params]

Dispatch(p) ==
    /\ seq' = seq + 1
    /\ running' = running \cup {[id |-> seq + 1, params |-> p]}
    /\ outcome' = outcome @@ (seq + 1 :> "pending")

Init ==
    \E r \in Rows, i \in Inputs :
        /\ cursor = r
        /\ input = i
        \* The driver's first focus emit primes the pump with fetch #1.
        /\ seq = 1
        /\ running = {[id |-> 1, params |-> <<r, i>>]}
        /\ mailbox = <<>>
        /\ pane = <<>>
        /\ applied = 0
        /\ outcome = (1 :> "pending")
        /\ moves = 0

\* handleCursorChange: set cursorState, then startCursorFetch for every
\* binding this driver feeds.
MoveCursor(r) ==
    /\ moves < MaxMoves
    /\ r # cursor
    /\ cursor' = r
    /\ moves' = moves + 1
    /\ Dispatch(<<r, input>>)
    /\ UNCHANGED <<input, mailbox, pane, applied>>

\* commitInput: record the committed value, refetch every binding that
\* reads it.
CommitInput(v) ==
    /\ moves < MaxMoves
    /\ v # input
    /\ input' = v
    /\ moves' = moves + 1
    /\ Dispatch(<<cursor, v>>)
    /\ UNCHANGED <<cursor, mailbox, pane, applied>>

\* The goroutine returns: a cache hit, a load, or an error. Hits come back
\* at once, so a revisited row overtakes a slow first visit, which is the
\* order the counterexample needs.
Complete(q, ok) ==
    /\ q \in running
    /\ running' = running \ {q}
    /\ mailbox' = Append(mailbox, [id |-> q.id, params |-> q.params, ok |-> ok])
    /\ UNCHANGED <<cursor, input, seq, pane, applied, outcome, moves>>

\* applyCursorFetch: an error goes to the statusbar and leaves the pane as
\* it was. Data goes straight onto the pane. At the sync commit nothing
\* compares the reply with the cursor it was fetched for.
Deliver ==
    /\ mailbox # <<>>
    /\ LET m == Head(mailbox) IN
        /\ mailbox' = Tail(mailbox)
        /\ outcome' = [outcome EXCEPT ![m.id] = IF m.ok THEN "ok" ELSE "err"]
        /\ IF m.ok /\ (~Guarded \/ m.id > applied)
             THEN /\ pane' = m.params
                  /\ applied' = m.id
             ELSE UNCHANGED <<pane, applied>>
    /\ UNCHANGED <<cursor, input, seq, running, moves>>

Next ==
    \/ \E r \in Rows : MoveCursor(r)
    \/ \E v \in Inputs : CommitInput(v)
    \/ \E q \in running, ok \in BOOLEAN : Complete(q, ok)
    \/ Deliver

Spec == Init /\ [][Next]_vars

-----------------------------------------------------------------------------
TypeOK ==
    /\ cursor \in Rows
    /\ input \in Inputs
    /\ seq \in 1..(MaxMoves + 1)
    /\ running \subseteq Req
    /\ pane \in Params \cup {<<>>}
    /\ moves \in 0..MaxMoves

Settled == running = {} /\ mailbox = <<>>

\* THE PROPERTY. Every fetch has answered, and the newest one (the one for
\* where the user is now) succeeded, so the pane shows that data.
PaneShowsLatestWhenSettled ==
    (Settled /\ outcome[seq] = "ok") => pane = <<cursor, input>>

\* Every dispatch is for where the user was at that moment. This is a
\* sanity check that the model wires params the way startCursorFetch
\* does. It holds in both variants.
NewestIsCurrent ==
    \A q \in running : q.id = seq => q.params = <<cursor, input>>
=============================================================================
