# Multithreaded Data Processing System

Worker threads take tasks from a shared queue, process them with a simulated
delay, and write results to a shared file. Implemented in Java and Go.

## Java
    cd java
    javac *.java
    java Main

## Go (requires Go 1.19+)
    cd go
    go run .
    go run . -out /nonexistent/results.txt   # file error demo
    go run . -timeout 3s -slow               # timeout demo

Output is written to `results.txt` and `app.log` in the folder you run from.