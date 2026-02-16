# Assignment 1: Native Durable Execution Engine (Go)

## Overview
This project implements a **Durable Execution Engine** in Go.  
A durable workflow can crash at any time and when restarted, it resumes from the exact point of failure **without re-executing already completed side effects**.

This is inspired by durable workflow systems like Temporal / Cadence / Azure Durable Functions.

---

## Key Idea
Any side-effect operation (API call, DB insert, email send, etc.) must be wrapped inside:

```go
engine.Step(ctx, "step-id", func() (T, error) {
    // side effect
})
