# From the lead, 1
Two more faults for this unit, seen in the real app:
10. While the Discard or Delete Repo dialog is open, the held row draws a countdown stuck at "0" with the undo icon. Wanted: no countdown and no undo while the dialog is open (Delete Repo holds the row without a countdown at all); the 8 second countdown starts only when the removal is really counting down.
11. The Attach files dialog says "1 KB" for a 10-byte file, the composer chip says "10 bytes". Wanted: the same text for the same size everywhere in the desktop app, with exact bytes below 1 KB. If the dialog is not drawn in app/desktop, say so and leave it.
One commit each, failing test first.
