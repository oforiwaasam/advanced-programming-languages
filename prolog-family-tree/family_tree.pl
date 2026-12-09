% ============================================================
% Family Tree Program in Prolog
% MSCS632 - Advanced Programming Languages
% ============================================================
% Run with:  swipl -s family_tree.pl
% ============================================================

% ---------- 1. Basic facts -----------------------------------
% parent(Parent, Child).
% Three generations below George/Martha: Robert/Linda/Susan
%   -> Michael/Emily/Sarah/David/Daniel -> Olivia/Lucas/Noah/Ethan/Grace

% Generation 1 -> 2
parent(george, robert).
parent(george, linda).
parent(george, susan).
parent(martha, robert).
parent(martha, linda).
parent(martha, susan).

% Generation 2 -> 3
parent(robert, michael).
parent(robert, emily).
parent(jennifer, michael).
parent(jennifer, emily).

parent(linda, sarah).
parent(linda, david).
parent(paul, sarah).
parent(paul, david).

parent(susan, daniel).
parent(kevin, daniel).

% Generation 3 -> 4
parent(emily, lucas).
parent(mark, lucas).
parent(david, grace).
parent(rachel, grace).
parent(michael, olivia).
parent(anna, olivia).
parent(sarah, noah).
parent(sarah, ethan).
parent(tom, noah).
parent(tom, ethan).

% Gender facts
male(george).
male(robert).
male(paul).
male(kevin).
male(michael).
male(david).
male(daniel).
male(tom).
male(noah).
male(ethan).
male(mark).
male(lucas).

female(martha).
female(linda).
female(susan).
female(jennifer).
female(emily).
female(sarah).
female(anna).
female(olivia).
female(rachel).
female(grace).

% ---------- 2. Derived relationships -------------------------

% father/mother
father(X, Y) :- parent(X, Y), male(X).
mother(X, Y) :- parent(X, Y), female(X).

% child(X, Y): X is a child of Y
child(X, Y) :- parent(Y, X).

% ancestor_at(X, Y, N): X is exactly N generations above Y (recursive)
ancestor_at(X, Y, 1) :- parent(X, Y).
ancestor_at(X, Y, N) :-
    N > 1,
    parent(X, Z),
    M is N - 1,
    ancestor_at(Z, Y, M).

% grandparent(X, Y): X is a grandparent of Y (2 generations up)
grandparent(X, Y) :- ancestor_at(X, Y, 2).

% sibling(X, Y): X and Y share at least one parent and are different people.
% The \+ clause keeps only the alphabetically first shared parent, so a pair
% with two shared parents is proven once, not twice (no duplicate solutions).
sibling(X, Y) :-
    parent(P, X),
    parent(P, Y),
    X \= Y,
    \+ ( parent(Q, X), parent(Q, Y), Q @< P ).

% cousin(X, Y): a parent of X and a parent of Y are siblings
cousin(X, Y) :-
    parent(PX, X),
    parent(PY, Y),
    sibling(PX, PY).

% brother/sister, uncle/aunt (extras that build on sibling)
brother(X, Y) :- sibling(X, Y), male(X).
sister(X, Y)  :- sibling(X, Y), female(X).
uncle(X, Y)   :- parent(P, Y), brother(X, P).
aunt(X, Y)    :- parent(P, Y), sister(X, P).

% ---------- 4. Recursive rules -------------------------------

% ancestor(X, Y): X is a direct or indirect ancestor of Y
ancestor(X, Y) :- parent(X, Y).
ancestor(X, Y) :- parent(X, Z), ancestor(Z, Y).

% descendant(X, Y): X is a direct or indirect descendant of Y
descendant(X, Y) :- ancestor(Y, X).

% ---------- 3. Query helpers (duplicate-free lists) ----------

% children_of(Person, List)
children_of(P, L) :- setof(C, parent(P, C), L), !.
children_of(_, []).

% siblings_of(Person, List)
siblings_of(P, L) :- setof(S, sibling(P, S), L), !.
siblings_of(_, []).

% cousins_of(Person, List)
cousins_of(P, L) :- setof(C, cousin(P, C), L), !.
cousins_of(_, []).

% descendants_of(Person, List)
descendants_of(P, L) :- setof(D, descendant(D, P), L), !.
descendants_of(_, []).

% ancestors_of(Person, List)
ancestors_of(P, L) :- setof(A, ancestor(A, P), L), !.
ancestors_of(_, []).

% grandparents_of(Person, List)
grandparents_of(P, L) :- setof(G, grandparent(G, P), L), !.
grandparents_of(_, []).