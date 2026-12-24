Lead note (16:30 UTC): extensions/git/ui/src/removerepo belongs to unit HG1 now (it is changing the Delete Repo dialog); please do not edit it.

Lead answer (18:15 UTC): fault 17: yes, extensions/git/internal/review is yours now; take it first. Every reader and writer (page, panel, agent tools, commit and merge gates, Viewed) uses the one folder owner key; a flow must show a page comment reaching the agent's tool and blocking the merge. Comments already stored under the old key only exist in test builds: no migration for them.
Fault 13: yes, you may change status, change, decorate and app for the stored fork point, as develop does it. HG1 edits decorate too: keep that change small.
Also take HG1's 22 (review header shows an empty target when the parent is detached) and your 15. New freeze for you: FINISHED by 19:30 UTC; list the rest as open.

Lead note (18:56 UTC): when you are done, know that the joined branch has ONE guard against merging into a parent that is not on a branch: combiner.attached reads the parent's real HEAD, text "The parent is not on a branch. Check one out there, then merge again." (origin/claude/ext-join b11b088775). Do not add another. HG2 only: in internal/change/blocker/obstacles.go a parent with an empty branch that is also locked or conflicted would give a note with a blank name ("  is protected"): fix it there if it can happen.
