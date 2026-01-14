# Race Conditions in Concurrent Programming

## What is a Race Condition?

A race condition occurs when two or more threads access shared data concurrently, and at least one thread modifies the data. The final result depends on the timing of how the threads are scheduled.

## Common Causes

1. **Unsynchronized Access**: Multiple threads accessing shared variables without proper locking
2. **Non-Atomic Operations**: Operations that appear atomic but are actually multiple steps
3. **Missing Memory Barriers**: Lack of proper memory synchronization primitives

## Example

```go
var counter int

func increment() {
    counter++ // NOT atomic! Read, increment, write
}
```

## Solutions

- Use mutexes or locks
- Use atomic operations
- Use channels for communication
- Avoid shared mutable state
