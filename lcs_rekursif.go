package main

func LCSRecursiveHelper(x string, y string, i int, j int, memo [][]int) int {
	if i == 0 || j == 0 {
		return 0
	}
	if memo[i][j] != -1 {
		return memo[i][j]
	}
	if x[i-1] == y[j-1] {
		memo[i][j] = 1 + LCSRecursiveHelper(x, y, i-1, j-1, memo)
	} else {
		atas := LCSRecursiveHelper(x, y, i-1, j, memo)
		kiri := LCSRecursiveHelper(x, y, i, j-1, memo)
		if atas > kiri {
			memo[i][j] = atas
		} else {
			memo[i][j] = kiri
		}
	}
	return memo[i][j]
}	

func LCSRecursive(x string, y string) int {
	m := len(x)
	n := len(y)
	memo := make([][]int, m+1)
	for i := 0; i <= m; i++ {
		memo[i] = make([]int, n+1)
		for j := 0; j <= n; j++ {
			memo[i][j] = -1
		}
	}

	return LCSRecursiveHelper(x, y, m, n, memo)
}