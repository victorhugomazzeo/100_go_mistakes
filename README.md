# 100 Go Mistakes

Estudo do livro *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi).
Cada mistake vira uma pasta com um `main.go` executável que mostra o erro e a correção.

## Como rodar

```sh
go run ./001-unintended-variable-shadowing
```

## Progresso

| #   | Mistake                        | Pasta                                                                 |
| --- | ------------------------------ | --------------------------------------------------------------------- |
| 1   | Unintended variable shadowing  | [001-unintended-variable-shadowing](001-unintended-variable-shadowing) |
| 2   | Unnecessary nested code        | [002-unnecessary-nested-code](002-unnecessary-nested-code)             |
| 3   | Misusing init functions        | [003-misusing-init-functions](003-misusing-init-functions)             |
| 4   | Overusing getters and setters  | [004-overusing-getters-and-setters](004-overusing-getters-and-setters) |
| 5   | Interface pollution            | [005-interface-pollution](005-interface-pollution)                     |
| 6   | Interface on the producer side | [006-interface-on-the-producer-side](006-interface-on-the-producer-side) |
| 7   | Returning interfaces           | [007-returning-interfaces](007-returning-interfaces)                   |
| 8   | any says nothing               | [008-any-says-nothing](008-any-says-nothing)                           |
| 9   | Being confused about when to use generics | [009-being-confused-about-when-to-use-generics](009-being-confused-about-when-to-use-generics) |
| 10  | Not being aware of the possible problems with type embedding | [010-not-being-aware-of-the-possible-problems-with-type-embedding](010-not-being-aware-of-the-possible-problems-with-type-embedding) |
| 11  | Not using the functional options pattern | [011-not-using-the-functional-options-pattern](011-not-using-the-functional-options-pattern) |
| 12  | Project misorganization | [012-project-misorganization](012-project-misorganization) |
| 13  | Creating utility packages | [013-creating-utility-packages](013-creating-utility-packages) |
| 14  | Ignoring package name collisions | [014-ignoring-package-name-collisions](014-ignoring-package-name-collisions) |
| 15  | Missing code documentation | [015-missing-code-documentation](015-missing-code-documentation) |
| 16  | Not using linters | [016-not-using-linters](016-not-using-linters) |
| 17  | Creating confusion with octal literals | [017-creating-confusion-with-octal-literals](017-creating-confusion-with-octal-literals) |
| 18  | Neglecting integer overflows | [018-neglecting-integer-overflows](018-neglecting-integer-overflows) |
| 19  | Not understanding floating-points | [019-not-understanding-floating-points](019-not-understanding-floating-points) |
| 20  | Not understanding slice length and capacity | [020-not-understanding-slice-length-and-capacity](020-not-understanding-slice-length-and-capacity) |
| 21  | Inefficient slice initialization | [021-inefficient-slice-initialization](021-inefficient-slice-initialization) |
| 22  | Being confused about nil vs. empty slices | [022-being-confused-about-nil-vs-empty-slices](022-being-confused-about-nil-vs-empty-slices) |
| 23  | Not properly checking if a slice is empty | [023-not-properly-checking-if-a-slice-is-empty](023-not-properly-checking-if-a-slice-is-empty) |
| 24  | Not making slice copies correctly | [024-not-making-slice-copies-correctly](024-not-making-slice-copies-correctly) |
| 25  | Unexpected side effects using slice append | [025-unexpected-side-effects-using-slice-append](025-unexpected-side-effects-using-slice-append) |
| 26  | Slices and memory leaks | [026-slices-and-memory-leaks](026-slices-and-memory-leaks) |
| 27  | Inefficient map initialization | [027-inefficient-map-initialization](027-inefficient-map-initialization) |
| 28  | Maps and memory leaks | [028-maps-and-memory-leaks](028-maps-and-memory-leaks) |
| 29  | Comparing values incorrectly | [029-comparing-values-incorrectly](029-comparing-values-incorrectly) |
| 30  | Ignoring that elements are copied in range loops | [030-ignoring-that-elements-are-copied-in-range-loops](030-ignoring-that-elements-are-copied-in-range-loops) |
| 31  | Ignoring how arguments are evaluated in range loops | [031-ignoring-how-arguments-are-evaluated-in-range-loops](031-ignoring-how-arguments-are-evaluated-in-range-loops) |
| 32  | Ignoring the impacts of using pointer elements in range loops (obsoleto desde o Go 1.22) | [032-ignoring-the-impacts-of-using-pointer-elements-in-range-loops](032-ignoring-the-impacts-of-using-pointer-elements-in-range-loops) |
| 33  | Making wrong assumptions during map iterations | [033-making-wrong-assumptions-during-map-iterations](033-making-wrong-assumptions-during-map-iterations) |
| 34  | Ignoring how the break statement works | [034-ignoring-how-the-break-statement-works](034-ignoring-how-the-break-statement-works) |
| 35  | Using defer inside a loop | [035-using-defer-inside-a-loop](035-using-defer-inside-a-loop) |
| 36  | Not understanding the concept of rune | [036-not-understanding-the-concept-of-rune](036-not-understanding-the-concept-of-rune) |
| 37  | Inaccurate string iteration | [037-inaccurate-string-iteration](037-inaccurate-string-iteration) |
| 38  | Misusing trim functions | [038-misusing-trim-functions](038-misusing-trim-functions) |
| 39  | Under-optimized strings concatenation | [039-under-optimized-strings-concatenation](039-under-optimized-strings-concatenation) |
| 40  | Useless string conversions | [040-useless-string-conversions](040-useless-string-conversions) |
| 41  | Substring and memory leaks | [041-substring-and-memory-leaks](041-substring-and-memory-leaks) |
| 42  | Not knowing which type of receiver to use | [042-not-knowing-which-type-of-receiver-to-use](042-not-knowing-which-type-of-receiver-to-use) |
| 43  | Never using named result parameters | [043-never-using-named-result-parameters](043-never-using-named-result-parameters) |
| 44  | Unintended side effects with named result parameters | [044-unintended-side-effects-with-named-result-parameters](044-unintended-side-effects-with-named-result-parameters) |
| 45  | Returning a nil receiver | [045-returning-a-nil-receiver](045-returning-a-nil-receiver) |
| 46  | Using a filename as a function input | [046-using-a-filename-as-a-function-input](046-using-a-filename-as-a-function-input) |
| 47  | Ignoring how defer arguments and receivers are evaluated | [047-ignoring-how-defer-arguments-and-receivers-are-evaluated](047-ignoring-how-defer-arguments-and-receivers-are-evaluated) |
| 48  | Panicking | [048-panicking](048-panicking) |
| 49  | Ignoring when to wrap an error | [049-ignoring-when-to-wrap-an-error](049-ignoring-when-to-wrap-an-error) |
| 50  | Comparing an error type inaccurately | [050-comparing-an-error-type-inaccurately](050-comparing-an-error-type-inaccurately) |
| 51  | Comparing an error value inaccurately | [051-comparing-an-error-value-inaccurately](051-comparing-an-error-value-inaccurately) |
| 52  | Handling an error twice | [052-handling-an-error-twice](052-handling-an-error-twice) |
| 53  | Not handling an error | [053-not-handling-an-error](053-not-handling-an-error) |
| 54  | Not handling defer errors | [054-not-handling-defer-errors](054-not-handling-defer-errors) |
| 55  | Mixing up concurrency and parallelism | [055-mixing-up-concurrency-and-parallelism](055-mixing-up-concurrency-and-parallelism) |
| 56  | Thinking concurrency is always faster | [056-thinking-concurrency-is-always-faster](056-thinking-concurrency-is-always-faster) |
| 57  | Being puzzled about when to use channels or mutexes | [057-being-puzzled-about-when-to-use-channels-or-mutexes](057-being-puzzled-about-when-to-use-channels-or-mutexes) |
| 58  | Not understanding race problems | [058-not-understanding-race-problems](058-not-understanding-race-problems) |
| 59  | Not understanding the concurrency impacts of a workload type | [059-not-understanding-the-concurrency-impacts-of-a-workload-type](059-not-understanding-the-concurrency-impacts-of-a-workload-type) |
| 60  | Misunderstanding Go contexts | [060-misunderstanding-go-contexts](060-misunderstanding-go-contexts) |
| 61  | Propagating an inappropriate context | [061-propagating-an-inappropriate-context](061-propagating-an-inappropriate-context) |
| 62  | Starting a goroutine without knowing when to stop it | [062-starting-a-goroutine-without-knowing-when-to-stop-it](062-starting-a-goroutine-without-knowing-when-to-stop-it) |
| 63  | Not being careful with goroutines and loop variables (obsoleto desde o Go 1.22) | [063-not-being-careful-with-goroutines-and-loop-variables](063-not-being-careful-with-goroutines-and-loop-variables) |
| 64  | Expecting a deterministic behavior using select and channels | [064-expecting-a-deterministic-behavior-using-select-and-channels](064-expecting-a-deterministic-behavior-using-select-and-channels) |
| 65  | Not using notification channels | [065-not-using-notification-channels](065-not-using-notification-channels) |
| 66  | Not using nil channels | [066-not-using-nil-channels](066-not-using-nil-channels) |
| 67  | Being puzzled about channel size | [067-being-puzzled-about-channel-size](067-being-puzzled-about-channel-size) |
| 68  | Forgetting about possible side effects with string formatting | [068-forgetting-about-possible-side-effects-with-string-formatting](068-forgetting-about-possible-side-effects-with-string-formatting) |
| 69  | Creating data races with append | [069-creating-data-races-with-append](069-creating-data-races-with-append) |
| 70  | Using mutexes inaccurately with slices and maps | [070-using-mutexes-inaccurately-with-slices-and-maps](070-using-mutexes-inaccurately-with-slices-and-maps) |
| 71  | Misusing sync.WaitGroup | [071-misusing-sync-waitgroup](071-misusing-sync-waitgroup) |
| 72  | Forgetting about sync.Cond | [072-forgetting-about-sync-cond](072-forgetting-about-sync-cond) |
| 73  | Not using errgroup | [073-not-using-errgroup](073-not-using-errgroup) |
| 74  | Copying a sync type | [074-copying-a-sync-type](074-copying-a-sync-type) |
| 75  | Providing a wrong time duration | [075-providing-a-wrong-time-duration](075-providing-a-wrong-time-duration) |
| 76  | time.After and memory leaks (obsoleto desde o Go 1.23) | [076-time-after-and-memory-leaks](076-time-after-and-memory-leaks) |
| 77  | Common JSON-handling mistakes | [077-common-json-handling-mistakes](077-common-json-handling-mistakes) |
| 78  | Common SQL mistakes | [078-common-sql-mistakes](078-common-sql-mistakes) |
