
package main

func LCSRecursiveHelper(x string, y string, i int, j int) int {
    // Kondisi dasar
    if i == 0 || j == 0 {
        return 0
    }

    // Jika karakter sama
    if x[i-1] == y[j-1] {
        return 1 + LCSRecursiveHelper(x, y, i-1, j-1)
    }

    // Jika karakter berbeda
    atas := LCSRecursiveHelper(x, y, i-1, j)
    kiri := LCSRecursiveHelper(x, y, i, j-1)

    if atas > kiri {
        return atas
    }

    return kiri
}

func LCSRecursive(x string, y string) int {
    return LCSRecursiveHelper(x, y, len(x), len(y))
}
