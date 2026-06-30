
# 2048

These days I spend most of my time at home, and I like programming for fun <b>which I think is the best reason to code</b>.
After seeing some beautiful [raylib](https://www.raylib.com/) project, I decided to make a game with Go + raylib, and I really enjoyed it.

---

<p align="center">
  <img src="./gameplay.gif" alt="Game Demo">
</p>

<p align="center">
   <i> Here’s my version of the classic 2048 game. 🎮🧱</i>
</p>

## Run

After cloning:

```bash
go mod tidy
go run main.go
```

### Build (optimized)

```bash
go build -ldflags="-s -w" -o 2048 .
```

## TODO
- [ ] leaderboard
