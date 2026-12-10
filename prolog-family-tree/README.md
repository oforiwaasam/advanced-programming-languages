# Family Tree Program in Prolog

A small Prolog program that models a four-generation family and answers questions about it through logical inference: parents, children, siblings, cousins, grandparents, and recursive ancestor/descendant relationships.

Built for **MSCS632: Advanced Programming Languages**, University of the Cumberlands.

## Repository contents

| File | Description |
|------|-------------|
| `family_tree.pl` | The full program: facts, rules, and query helpers |
| `README.md` | This file |

## Running the program

### Option 1: SWI-Prolog (local)

Install [SWI-Prolog](https://www.swi-prolog.org/Download.html), then from the repo folder:

```
swipl -s family_tree.pl
```

At the `?-` prompt, type a query and end it with a period:

```
?- children_of(george, L).
L = [linda, robert, susan].
```

Useful commands: `make.` reloads the file after edits, and `halt.` exits.

### Option 2: SWISH (browser, no install)

1. Open <https://swish.swi-prolog.org>.
2. Paste the contents of `family_tree.pl` into the editor.
3. Type queries in the box at the bottom right and click **Run!**. SWISH already supplies the `?-`, so enter only the query itself, e.g. `children_of(george, L).`

For yes/no queries, `once(cousin(olivia, lucas)).` avoids the *Next / Stop* buttons that SWISH shows when Prolog has untried alternatives.

## The family

```
George + Martha
├── Robert + Jennifer
│   ├── Michael + Anna ── Olivia
│   └── Emily + Mark ──── Lucas
├── Linda + Paul
│   ├── Sarah + Tom ───── Noah, Ethan
│   └── David + Rachel ── Grace
└── Susan + Kevin
    └── Daniel
```

## How it is built

### Facts

- `parent(Parent, Child).` The only relationship stored directly.
- `male(Person).` and `female(Person).`

Every other relationship is derived by rules, so nothing is stored twice.

### Rules

| Rule | Meaning |
|------|---------|
| `father/2`, `mother/2` | A parent who is male / female |
| `child(X, Y)` | X is a child of Y |
| `grandparent(X, Y)` | X is exactly two generations above Y (uses the recursive helper `ancestor_at/3`) |
| `sibling(X, Y)` | X and Y share a parent and are different people |
| `cousin(X, Y)` | A parent of X and a parent of Y are siblings |
| `brother/2`, `sister/2` | A male / female sibling |
| `uncle/2`, `aunt/2` | A brother / sister of one of Y's parents |
| `ancestor(X, Y)` | X is a direct or indirect ancestor of Y (recursive) |
| `descendant(X, Y)` | X is a direct or indirect descendant of Y |

### Query helpers

These return clean, sorted, duplicate-free lists using `setof/3`, and return `[]` when there are no results:

`children_of/2`, `siblings_of/2`, `cousins_of/2`, `grandparents_of/2`, `ancestors_of/2`, `descendants_of/2`

## Sample queries and output

```
?- children_of(george, L).
L = [linda, robert, susan].

?- siblings_of(michael, L).
L = [emily].

?- siblings_of(olivia, L).
L = [].

?- cousins_of(michael, L).
L = [daniel, david, sarah].

?- cousin(olivia, lucas).
true.

?- cousin(michael, emily).        % siblings, not cousins
false.

?- cousin(olivia, noah).          % second cousins
false.

?- grandparents_of(olivia, L).
L = [jennifer, robert].

?- grandparent(george, olivia).   % great-grandparent
false.

?- ancestor(george, olivia).
true.

?- ancestors_of(olivia, L).
L = [anna, george, jennifer, martha, michael, robert].

?- descendants_of(robert, L).
L = [emily, lucas, michael, olivia].

?- descendants_of(george, L).
L = [daniel, david, emily, ethan, grace, linda, lucas, michael, noah, olivia, robert, sarah, susan].

?- uncle(X, noah).
X = david.

?- aunt(X, olivia).
X = emily.
```

## Design notes

- **Recursion.** `ancestor/2` has a base case (`parent`) and a recursive case (a parent of an ancestor); `descendant/2` is its reverse. `grandparent/2` is defined through `ancestor_at/3`, a recursive helper that counts generations upward.
- **`sibling/2` needs `X \= Y`.** Without it, everyone is their own sibling.
- **Duplicate solutions.** A pair who share two parents (such as Michael and Emily) would otherwise be proven twice. `sibling/2` therefore only counts the alphabetically first shared parent, and the list helpers use `setof/3`.
- **Half-siblings count as siblings.** Sharing just one parent is enough.
- **Cousins are first cousins only.** Siblings and second cousins correctly return `false`.

## Author

Lily O. Sam, MSCS632 Advanced Programming Languages, University of the Cumberlands.