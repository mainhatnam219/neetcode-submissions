func numIslands(grid [][]byte) int {
    var dfs func(r, c int)
    dfs = func(r, c int) {
        // Out of bounds hoặc không phải '1' → dừng
        if r < 0 || r >= len(grid) ||
           c < 0 || c >= len(grid[0]) ||
           grid[r][c] != '1' {
            return
        }
        grid[r][c] = '0' // đánh dấu visited
        dfs(r+1, c)      // xuống
        dfs(r-1, c)      // lên
        dfs(r, c+1)      // phải
        dfs(r, c-1)      // trái
    }

    count := 0
    for r := range grid {
        for c := range grid[r] {
            if grid[r][c] == '1' {
                dfs(r, c)
                count++
            }
        }
    }
    return count
}