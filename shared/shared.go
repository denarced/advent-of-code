package shared

import (
	"fmt"
	"math"
	"os"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"

	"github.com/denarced/advent-of-code/shared/inr"
)

var (
	RealEast              = Direction{X: 1, Y: 0}
	RealSouth             = Direction{X: 0, Y: -1}
	RealWest              = Direction{X: -1, Y: 0}
	RealNorth             = Direction{X: 0, Y: 1}
	RealPrimaryDirections = []Direction{
		RealEast,
		RealSouth,
		RealWest,
		RealNorth,
	}
	RealSouthEast        = Direction{X: 1, Y: -1}
	RealSouthWest        = Direction{X: -1, Y: -1}
	RealNorthWest        = Direction{X: -1, Y: 1}
	RealNorthEast        = Direction{X: 1, Y: 1}
	RealMiddleDirections = []Direction{
		RealSouthEast,
		RealSouthWest,
		RealNorthWest,
		RealNorthEast,
	}
	RealDirections = append(RealPrimaryDirections, RealMiddleDirections...)

	DirNorth   = Direction{X: 0, Y: -1}
	DirEast    = Direction{X: 1, Y: 0}
	DirSouth   = Direction{X: 0, Y: 1}
	DirWest    = Direction{X: -1, Y: 0}
	Directions = []Direction{
		DirEast,
		{X: 1, Y: -1},
		DirNorth,
		{X: -1, Y: -1},
		DirWest,
		{X: -1, Y: 1},
		DirSouth,
		{X: 1, Y: 1},
	}
)

func Abs[T Number](i T) T {
	if i < 0 {
		return -i
	}
	return i
}

func Die(err error, message string) {
	if err == nil {
		return
	}
	fmt.Fprintf(os.Stderr, "Die. Message: \"%s\". Error: %s.\n", message, err)
	//revive:disable-next-line:deep-exit
	os.Exit(2)
}

// If "must" isn't true, panic with message "message".
func Assert(must bool, message string) {
	if must {
		return
	}
	Logger.Error("Drop the axe: Assert failed.", "message", message)
	panic(message)
}

func Or[T any](o bool, yes, no T) T {
	if o {
		return yes
	}
	return no
}

func ReadLinesFromFile(filep string) (lines []string, err error) {
	return inr.ReadPath(filep)
}

func ToColumns(s []string) (left []string, right []string) {
	Logger.Info("Split slice content to two coluns.", "length", len(s))
	for _, each := range s {
		pieces := trim(strings.Split(each, " "))
		left = append(left, pieces[0])
		right = append(right, pieces[1])
	}
	return
}

func trim(s []string) (trimmed []string) {
	for _, each := range s {
		aTrimmed := strings.TrimSpace(each)
		if aTrimmed == "" {
			continue
		}
		trimmed = append(trimmed, aTrimmed)
	}
	return
}

type Number interface {
	uint | uint8 | uint16 | uint32 | uint64 | int | int8 | int16 | int32 | int64 | float32 | float64
}

func Max[T Number](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Min[T Number](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func ToIntTable(s []string) (table [][]int) {
	for _, each := range s {
		cells := strings.Fields(each)
		var row []int
		for _, c := range cells {
			n, err := strconv.Atoi(c)
			if err != nil {
				panic("Invalid number: " + c)
			}
			row = append(row, n)
		}
		if row == nil {
			panic("Empty row")
		}
		table = append(table, row)
	}
	return
}

type Direction struct {
	X int
	Y int
}

func (v Direction) TurnRight() Direction {
	if v == DirNorth {
		return DirEast
	}
	if v == DirEast {
		return DirSouth
	}
	if v == DirSouth {
		return DirWest
	}
	if v == DirWest {
		return DirNorth
	}
	panic("no direction")
}

func (v Direction) TurnRealRight() Direction {
	switch v {
	case RealEast:
		return RealSouth
	case RealSouth:
		return RealWest
	case RealWest:
		return RealNorth
	case RealNorth:
		return RealEast
	default:
		panic("no direction")
	}
}

func (v Direction) TurnRealLeft() Direction {
	switch v {
	case RealEast:
		return RealNorth
	case RealSouth:
		return RealEast
	case RealWest:
		return RealSouth
	case RealNorth:
		return RealWest
	default:
		panic("no direction")
	}
}

func (v Direction) Reverse() Direction {
	return Direction{X: -v.X, Y: -v.Y}
}

type Loc struct {
	X int
	Y int
}

func ParseLoc(s string) Loc {
	var pieces []string
	if strings.Contains(s, " ") {
		pieces = strings.Fields(s)
	} else {
		pieces = strings.Split(s, "x")
	}
	if len(pieces) != 2 {
		panic(fmt.Sprintf("Invalid Loc string: %s.", s))
	}
	ints, err := ToInts(pieces)
	Die(err, "ParseLoc -> ToInts")
	return Loc{X: ints[0], Y: ints[1]}
}

func (v Loc) ToString() string {
	return fmt.Sprintf("%dx%d", v.X, v.Y)
}

func (v Loc) Delta(delta Loc) Loc {
	return Loc{X: v.X + delta.X, Y: v.Y + delta.Y}
}

func (v Loc) Rev() Loc {
	return Loc{X: -v.X, Y: -v.Y}
}

func ToInts(s []string) (nums []int, err error) {
	for _, each := range s {
		var n int
		n, err = strconv.Atoi(each)
		if err != nil {
			Logger.Error("Failed to convert to int.", "string", each, "err", err)
			return
		}
		nums = append(nums, n)
	}
	return
}

func StripPadding(lines []string) []string {
	stripped := make([]string, 0, len(lines))
	for _, each := range lines {
		stripped = append(stripped, strings.ReplaceAll(each, " ", ""))
	}
	return stripped
}

type Board struct {
	ReadOnly bool
	grid     [][]rune
}

func NewBoard(lines []string) *Board {
	brd := new(Board)
	width := 0
	brd.grid = createGrid(lines)
	height := len(brd.grid)
	if height > 0 {
		width = len(brd.grid[0])
	}
	Logger.Info("Board created, max coordinates.", "width", width, "height", height)
	return brd
}

func createGrid(lines []string) [][]rune {
	grid := make([][]rune, len(lines))
	lineCount := len(lines)
	for y := range lineCount {
		line := lines[Abs(y-lineCount+1)]
		grid[y] = []rune(line)
	}
	return grid
}

// Loc is in proper x-y coordinates.
//
// 2|
// 1|
// 0|
// ..---
// ..012
type BoardIterCb func(loc Loc, c rune) bool

// Iter iterates the board and continues when cb return true.
func (v *Board) Iter(cb BoardIterCb) {
	for y := range len(v.grid) {
		width := len(v.grid[y])
		for x := range width {
			if !cb(Loc{X: x, Y: y}, v.grid[y][x]) {
				return
			}
		}
	}
}

func (v *Board) Get(loc Loc) (c rune, ok bool) {
	x := loc.X
	y := loc.Y
	if x < 0 || y < 0 {
		return
	}
	if y >= len(v.grid) {
		return
	}
	line := v.grid[y]
	if x >= len(line) {
		return
	}
	c = line[x]
	ok = true
	return
}

func (v *Board) GetRelative(loc Loc) rune {
	x := ModForIndex(loc.X, v.GetWidth())
	y := ModForIndex(loc.Y, v.GetHeight())
	line := v.grid[y]
	return line[x]
}

func (v *Board) GetInt(loc Loc) (i int, ok bool) {
	var c rune
	c, ok = v.Get(loc)
	if !ok {
		return
	}
	i = int(c - '0')
	if i < 0 || 9 < i {
		panic("not a number, GetInt fails")
	}
	return
}

func (v *Board) GetOrDie(loc Loc) rune {
	c, ok := v.Get(loc)
	if !ok {
		panic(fmt.Sprintf("Can't find %v.", loc))
	}
	return c
}

func (v *Board) GetIntOrDie(loc Loc) int {
	c := v.GetOrDie(loc)
	i := int(c - '0')
	if i < 0 || 9 < i {
		panic("not a number, GetIntOrDie fails")
	}
	return i
}

func (v *Board) Set(loc Loc, c rune) {
	if v.ReadOnly {
		panic("Board is read-only.")
	}
	y := loc.Y
	if y < 0 || len(v.grid) <= y {
		Logger.Error("Illegal location for Y.", "loc", loc, "c", c)
		panic("Illegal location for Y.")
	}
	line := v.grid[y]
	x := loc.X
	if x < 0 || len(line) <= x {
		Logger.Error("Illegal location for X.", "loc", loc, "c", c)
		panic("Illegal location for X.")
	}
	line[x] = c
}

// NextTo return adjacent locations that contains c (rune or []rune).
func (v *Board) NextTo(loc Loc, c any, includeCorners bool) []Loc {
	var runes []rune
	switch v := c.(type) {
	case rune:
		runes = []rune{v}
	case []rune:
		runes = v
	default:
		panic("c must be rune or []rune")
	}
	locs := []Loc{}
	for _, xd := range []int{-1, 0, 1} {
		for _, yd := range []int{-1, 0, 1} {
			if xd == 0 && yd == 0 {
				continue
			}
			if !includeCorners && xd != 0 && yd != 0 {
				continue
			}
			near := Loc{X: loc.X + xd, Y: loc.Y + yd}
			atC, ok := v.Get(near)
			if ok && slices.Contains(runes, atC) {
				locs = append(locs, near)
			}
		}
	}
	return locs
}

func (v *Board) CountArea() int {
	height := len(v.grid)
	if height == 0 {
		return 0
	}
	width := len(v.grid[0])
	return width * height
}

func (v *Board) GetLines() []string {
	lines := []string{}
	for y := len(v.grid) - 1; y >= 0; y-- {
		line := string(v.grid[y])
		lines = append(lines, line)
	}
	return lines
}

func (v *Board) FindOrDie(c rune) Loc {
	var found *Loc
	v.Iter(func(eachLoc Loc, eachC rune) bool {
		if eachC == c {
			found = &eachLoc
			return false
		}
		return true
	})
	if found == nil {
		panic(fmt.Sprintf("Can't find %s.", string(c)))
	}
	return *found
}

func (v *Board) Copy() *Board {
	grid := make([][]rune, 0, len(v.grid))
	for _, line := range v.grid {
		grid = append(grid, append([]rune{}, line...))
	}

	return &Board{
		ReadOnly: v.ReadOnly,
		grid:     grid,
	}
}

func (v *Board) GetWidth() int {
	height := len(v.grid)
	if height == 0 {
		return 0
	}
	return len(v.grid[0])
}

func (v *Board) GetHeight() int {
	return len(v.grid)
}

// GetArea return width*height.
func (v *Board) GetArea() int {
	return v.GetWidth() * v.GetHeight()
}

func Pow(b, e int) int {
	if e == 0 {
		return 1
	}
	if e == 1 {
		return b
	}
	res := b
	for range e - 1 {
		res *= b
	}
	return res
}

type Pair[T any] struct {
	First  T
	Second T
}

func NewPair[T any](first, second T) Pair[T] {
	return Pair[T]{First: first, Second: second}
}

func (v Pair[T]) String() string {
	return fmt.Sprintf("%v-%v", v.First, v.Second)
}

func ParseIntOrDie(s string) int {
	i, err := strconv.Atoi(s)
	Die(err, s)
	return i
}

func DigitLength(i int) int {
	if i < 0 {
		Logger.Error("Invalid value for DigitLength. Must be >=0.", "value", i)
		panic("Invalid value for DigitLength.")
	}
	if i == 0 {
		return 1
	}
	return int(math.Log10(float64(i))) + 1
}

func SetupCPUProfiling(filen string) (callback func()) {
	callback = func() {}
	if _, ok := os.LookupEnv("aoc_profile"); !ok {
		return
	}
	f, err := os.Create(filen)
	if err != nil {
		Logger.Error("Failed to setup CPU profiling.", "err", err)
		return
	}
	err = pprof.StartCPUProfile(f)
	if err != nil {
		defer f.Close()
		Logger.Error("Failed to start CPU profiling.", "err", err)
		return
	}
	return func() {
		defer f.Close()
		defer pprof.StopCPUProfile()
	}
}

// SplitToBlocks splits lines with empty / blank lines.
func SplitToBlocks(lines []string) [][]string {
	var start int
	// Skip empty lines.
	for i := range lines {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed != "" {
			start = i
			break
		}
	}
	var blocks [][]string
	var current []string
	for i := start; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed != "" {
			current = append(current, trimmed)
			continue
		}
		if current != nil {
			blocks = append(blocks, current)
			current = nil
		}
	}
	if current != nil {
		blocks = append(blocks, current)
	}
	return blocks
}

func SubString(s string, length int) string {
	if len(s) < length {
		return s
	}
	return s[:length]
}

// Hash with DJB2.
func Hash(s []int) uint64 {
	var h uint64 = 5381
	for _, v := range s {
		h = h*33 + uint64(v)
	}
	return h
}

// Link is a link in a linked list.
type Link[T any] struct {
	Item   T
	Parent *Link[T]
}

// AddLink adds a new link to a linked list.
func AddLink[T any](parent *Link[T], item T) *Link[T] {
	return &Link[T]{
		Item:   item,
		Parent: parent,
	}
}

// ModForIndex performs modulo for using result as slice / array index.
func ModForIndex(index, length int) int {
	if length == 0 {
		return 0
	}
	return ((index % length) + length) % length
}

func DeriveGreatestCommonDivisor(a, b int) int {
	less, more := min(a, b), max(a, b)
	for {
		more = more % less
		if more == 0 {
			return less
		}
		less, more = min(less, more), max(less, more)
	}
}

func DeriveLeastCommonMultiple(a, b int, rest ...int) int {
	common := (a * b) / DeriveGreatestCommonDivisor(a, b)
	for _, each := range rest {
		common = (common * each) / DeriveGreatestCommonDivisor(common, each)
	}
	return common
}
