## 바뀌는 파일
- `go.mod`: 모듈 선언 (`module sstack-test`)
- `main.go`: 진입점. 환경변수(`TODO_FILE`)와 인자를 읽어 `run`을 호출하고 종료 코드로 끝낸다.
- `todo.go`: 저장소 로직(`load`, `save`, `add`)과 명령 처리(`run`)
- `todo_test.go`: spec 완료 기준 1~10을 확인하는 테스트
- `.gitignore`: 빌드 산출물 `sstack-test`를 무시한다.
- `AGENTS.md`: 빌드 명령을 `go build -o /dev/null ./...`로 바꿔 바이너리가 생기지 않게 한다.

## 작업 순서
- [x] 1. 모듈과 저장소 로직: `go.mod`를 만들고 `todo.go`에 `Item{ID int, Title string}`, `load(path)`(파일 없음 → 빈 목록, 깨진 JSON → 에러), `save(path, items)`, `add(items, title)`(최대 id + 1)를 구현한다. 확인: `go test ./... -run 'TestLoad|TestAdd'` (기준 1, 2, 4, 5, 8 중 저장소 부분)
  - 파일: `go.mod`, `todo.go`, `todo_test.go`
- [x] 2. 명령 처리: `todo.go`에 `run(args, path, stdout, stderr) int`를 구현한다. `add`는 인자를 공백으로 이어 붙여 trim한 뒤 빈 제목이면 종료 코드 1, `list`는 `<id>\t<제목>`을 출력, 알 수 없는 명령·무명령·깨진 JSON은 stderr 출력 후 종료 코드 1이며 파일은 건드리지 않는다. 확인: `go test ./... -run 'TestRun'` (기준 1~9)
  - 파일: `todo.go`, `todo_test.go`
- [x] 3. 진입점: `main.go`에서 `TODO_FILE`이 있으면 그 경로, 없으면 `todos.json`을 `run`에 넘기고 `os.Exit`한다. 확인: `go test ./... -run TestRunTodoFile`(기준 10, 경로 선택 함수), 빌드한 바이너리를 임시 `TODO_FILE`로 `add`·`list` 실행해 출력과 JSON 확인
  - 파일: `main.go`, `todo.go`, `todo_test.go`
- [x] 4. 최종 검사: `go build ./... && go vet ./... && gofmt -l .`와 `go test ./...` 전체 통과 (기준 11)

## 테스트
- 단위: `t.TempDir()`의 임시 파일로 `load`·`add`·`run`을 호출한다. stdout·stderr는 `bytes.Buffer`로 받아 출력과 종료 코드를 확인한다.
- 경계: 파일 없음, `[]`, 빈 파일, 깨진 JSON(파일 내용 불변 확인), 제목 없음·공백뿐, 여러 인자, 앞뒤 공백, 무명령·알 수 없는 명령.
- 수동: 바이너리를 빌드해 임시 `TODO_FILE`로 `add 우유 사기`, `add 빨래`, `list`를 실행하고 JSON 내용을 확인한다.

## 결정·메모
- 외부 의존성 없이 표준 라이브러리(`encoding/json`, `os`, `io`, `strings`, `fmt`)만 쓴다. 인자 파싱도 `flag` 없이 `args[0]`으로 분기한다.
- 테스트하기 쉽도록 `run`이 경로·인자·writer를 받고 `os.Exit`는 `main`에서만 부른다.
- 빈 파일(0바이트)은 `[]`와 같이 빈 목록으로 취급한다(기준 5). 공백만 있는 파일도 같다.
- JSON 저장 형식은 `[{"id":1,"title":"..."}]` 배열이고 들여쓰기해서 쓴다.
- 쓰기는 임시 파일에 쓴 뒤 `os.Rename`으로 교체해 쓰다 중단돼도 기존 파일이 깨지지 않게 한다.
- 구현이 달라지면 이 plan의 `## 바뀌는 파일`과 `## 결정·메모`를 같은 커밋에서 고친다.
- `go.mod`의 go 버전은 1.22로 두었다. 목록 정렬은 `slices.SortFunc`(id 오름차순)로 한다.
- 임시 파일은 대상 파일과 같은 디렉터리에 만들어 `os.Rename`이 같은 파일시스템에서 일어나게 한다.
- `go build ./...`가 모듈 루트에 `sstack-test` 바이너리를 만들어 실수로 커밋됐다. 추적을 풀고 `.gitignore`에 추가했으며, 빌드 명령은 `-o /dev/null`로 바꿨다.
