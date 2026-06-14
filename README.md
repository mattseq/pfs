# PFS - Parallel File Search

PFS is a small project written in Go as my introduction to the language. It walks through the filesystem from a given root directory to find lines with a given keyword. It uses basic goroutines to spawn multiple workers to scan files for a keyword and 2 channels to communicate jobs and results between goroutines and the main thread.
