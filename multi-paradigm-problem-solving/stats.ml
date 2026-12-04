(* stats.ml - Mean, median and mode of a list of integers (functional OCaml).

   Build:  ocamlopt stats.ml -o stats_ml
   Run:    ./stats_ml 4 1 2 2 3 3 9   (no arguments -> demo data) *)

module IntMap = Map.Make (Int)

let to_float = float_of_int
let sum xs = List.fold_left ( + ) 0 xs

(* Each statistic returns an option / list instead of raising on empty input. *)
let mean = function
  | [] -> None
  | xs -> Some (to_float (sum xs) /. to_float (List.length xs))

let median = function
  | [] -> None
  | xs ->
      let sorted = List.sort compare xs in
      let n = List.length sorted in
      if n mod 2 = 1 then Some (to_float (List.nth sorted (n / 2)))
      else
        let a = List.nth sorted ((n / 2) - 1) and b = List.nth sorted (n / 2) in
        Some (to_float (a + b) /. 2.0)

(* Build a value -> count map with a fold; every step returns a NEW map. *)
let frequencies xs =
  List.fold_left
    (fun m x ->
      IntMap.update x (function None -> Some 1 | Some c -> Some (c + 1)) m)
    IntMap.empty xs

(* Returns (modes, frequency); modes are ascending because Map is ordered. *)
let mode xs =
  let freq = frequencies xs in
  let top = IntMap.fold (fun _ c acc -> max c acc) freq 0 in
  let modes =
    IntMap.bindings freq
    |> List.filter (fun (_, c) -> c = top)
    |> List.map fst
  in
  (modes, top)

(* Extra: population standard deviation. *)
let std_dev xs =
  match mean xs with
  | None -> None
  | Some m ->
      let squares = List.map (fun x -> (to_float x -. m) ** 2.0) xs in
      Some (sqrt (List.fold_left ( +. ) 0.0 squares /. to_float (List.length xs)))

let show_ints xs = "[" ^ String.concat ", " (List.map string_of_int xs) ^ "]"
let show_float = function None -> "undefined" | Some f -> Printf.sprintf "%.2f" f

let report xs =
  match xs with
  | [] -> prerr_endline "Error: no data"
  | _ ->
      let modes, top = mode xs in
      let sorted = List.sort compare xs in
      Printf.printf "Input:   %s\n" (show_ints xs);
      Printf.printf "Sorted:  %s\n" (show_ints sorted);
      Printf.printf "Mean:    %s\n" (show_float (mean xs));
      Printf.printf "Median:  %s\n" (show_float (median xs));
      if top = 1 then print_endline "Mode:    none (every value occurs once)"
      else Printf.printf "Mode:    %s (each appears %d times)\n" (show_ints modes) top;
      Printf.printf "Std dev: %s\n" (show_float (std_dev xs));
      Printf.printf "Range:   %d to %d\n" (List.hd sorted)
        (List.fold_left (fun _ x -> x) 0 sorted)

let parse_int s =
  match int_of_string_opt s with
  | Some n -> n
  | None -> failwith (Printf.sprintf "'%s' is not a valid integer" s)

let () =
  match List.tl (Array.to_list Sys.argv) with
  | [] ->
      print_endline "(no arguments given - using demo data)";
      report [ 4; 1; 2; 2; 3; 3; 9 ]
  | args -> (
      match List.map parse_int args with
      | xs -> report xs
      | exception Failure msg ->
          prerr_endline ("Error: " ^ msg);
          exit 1)