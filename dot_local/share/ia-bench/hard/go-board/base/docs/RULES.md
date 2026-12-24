# Rules

The board has `Width` x `Height` cells; (0, 0) is the top left one. Some cells can be holes. A ship slides along a path
of neighbour cells (up, down, left, right). The path is the list of cells it goes over, with the first and the last one.
It can cross itself and go over the same cell several times.

## 1. Paths

A path is valid if it has at least one cell, all of them are on the board, none is a hole, and each one is a neighbour
of the previous one. `Capture` with a path that is not valid returns ErrPath.

## 2. Enclosure

2.1 A cell that is not in the path is enclosed if it is impossible to go from it to the outside of the board moving
between neighbours without stepping on the path. Diagonals do not count: a path that only touches itself at a corner
does close. Being at the edge of the board is not being enclosed: from the edge one goes outside.
2.2 Holes are enclosed like any other cell, and one can go through them. A path can enclose several separate areas.
2.3 The perimeter is the cells of the path that touch an enclosed cell, also diagonally.

## 3. Collapse

3.1 The collapse goes in layers. The first layer is the enclosed cells that are neighbours of the path; each one of the
following, the enclosed cells that are neighbours of the previous layer and are not in an earlier one. The areas
collapse at the same time: layer 1 has the first layer of all of them.

## 4. Things on the board

4.1 A thing has a cell and a kind: `Enemy`, `Anchor` or `Bonus`. There can be several in the same cell.
4.2 The ship smashes what the path goes over, in the order of the path, each thing once; several in the same cell, in
the order they were given. This also happens when nothing is enclosed. Anchors on the path are smashed too.
4.3 If an area holds an anchor that the path has not smashed, that area shatters: nothing in it is captured, and its
cells are not part of any layer. The other areas are not affected.
4.4 The rest of the things in the areas are captured, by layers, and inside a layer in the order of the cells and then
in the order they were given.

## 5. Score

5.1 Every smashed or captured enemy or anchor adds one to the combo and is worth 10 points times the combo after adding
it. A bonus adds 50 points and does not touch the combo.
5.2 Enemies captured in layer n are worth n times more.
5.3 When everything ends, if no area has shattered, something has been captured and the length of the path (number of
cells, repeated ones included) is at most twice the number of enclosed cells, the points of the captured things (not of
the smashed ones) are doubled.
