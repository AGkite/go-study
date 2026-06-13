# Go 语法教程：从 Java 转 Go（零基础 · 可手敲）

> 本文面向有 Java 基础的初学者。每个知识点都配有**可手敲的完整小例子**，并标注与 Java 的异同。
>
> 建议学习方式：新建目录 `playground/`，每节复制代码到单独 `.go` 文件运行验证。

---

## 目录

1. [环境与第一个程序](#1-环境与第一个程序)
2. [包、模块与 import](#2-包模块与-import)
3. [变量与基本类型](#3-变量与基本类型)
4. [常量与 iota](#4-常量与-iota)
5. [流程控制](#5-流程控制)
6. [函数](#6-函数)
7. [数组、切片与 Map](#7-数组切片与-map)
8. [结构体：Go 的「类」](#8-结构体go-的类)
9. [方法、接收者与构造函数](#9-方法接收者与构造函数)
10. [指针](#10-指针)
11. [接口与多态](#11-接口与多态)
12. [错误处理](#12-错误处理)
13. [defer、panic、recover](#13-deferpanicrecover)
14. [并发：goroutine 与 channel](#14-并发goroutine-与-channel)
15. [JSON 序列化](#15-json-序列化)
16. [常用标准库速查](#16-常用标准库速查)
17. [Java ↔ Go 对照表](#17-java--go-对照表)

---

## 1. 环境与第一个程序

### 概念

| Java | Go |
|------|-----|
| JDK + `javac` / `java` | Go 安装包 + `go` 命令 |
| Maven/Gradle 管理依赖 | `go mod` 管理模块 |
| 一个 public class 对应文件名 | **没有 class**，入口是 `package main` + `func main()` |

### 手敲示例

创建文件 `playground/01_hello.go`：

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, Go!")
}
```

运行：

```bash
go run playground/01_hello.go
```

### Java 对比

```java
public class Hello {
    public static void main(String[] args) {
        System.out.println("Hello, Java!");
    }
}
```

**关键差异：**

- Go 不需要 class 包裹，`main` 必须在 `package main` 里。
- `fmt.Println` 类似 `System.out.println`。
- Go 语句**不加分号**（编译器自动补）。

---

## 2. 包、模块与 import

### 概念

- **包（package）**：代码组织单位，类似 Java 的 package，但 Go 以**目录**为单位。
- **模块（module）**：由 `go.mod` 定义，类似 Maven 的 `groupId + artifactId`。
- **导入路径**：`import "模块名/子目录"`，导入的是**整个包**，不是单个文件。

### 手敲示例

初始化模块（在项目根目录执行一次）：

```bash
go mod init myapp
```

目录结构：

```
myapp/
├── go.mod
├── main.go
└── user/
    └── user.go
```

`user/user.go`：

```go
package user

// Name 首字母大写 = 导出（类似 Java public）
func Name() string {
	return "Alice"
}
```

`main.go`：

```go
package main

import (
	"fmt"
	"myapp/user" // 模块名/目录名
)

func main() {
	fmt.Println(user.Name())
}
```

### Java 对比

```java
// com.example.user.User.java
package com.example.user;
public class User {
    public static String name() { return "Alice"; }
}

// Main.java
import com.example.user.User;
```

| 点 | Java | Go |
|----|------|-----|
| 可见性 | `public/private/protected` | **首字母大小写**（包级） |
| 导入 | 导入类 | 导入包，用 `user.Name()` |
| 文件名 | public 类名 = 文件名 | **无要求**，同目录 `.go` 同属一包 |

---

## 3. 变量与基本类型

### 概念

Go 是**静态类型**语言（和 Java 一样），但类型推断更常用。

| Go 类型 | Java 近似 | 说明 |
|---------|-----------|------|
| `bool` | `boolean` | |
| `int`, `int64` | `int`, `long` | Go 的 `int` 随平台（32/64 位） |
| `float64` | `double` | 默认浮点用 float64 |
| `string` | `String` | **不可变**，UTF-8 |
| `byte` | `byte` | 实际是 `uint8` 别名 |
| `rune` | `char`（不完全等同） | Unicode 码点，实际是 `int32` |

### 手敲示例

文件 `playground/03_vars.go`：

```go
package main

import "fmt"

func main() {
	// 方式1：var 声明
	var age int = 20
	var name string = "Tom"

	// 方式2：类型推断
	city := "Beijing" // 短变量声明，只能在函数内用

	// 方式3：多变量
	var x, y = 1, 2
	a, b := 3, 4

	// 零值（未赋值时的默认值）
	var count int     // 0
	var ok bool       // false
	var s string      // ""
	fmt.Println(age, name, city, x, y, a, b, count, ok, s)

	// 类型转换必须显式（没有 Java 的隐式 widening 那么多）
	var i int = 42
	var f float64 = float64(i)
	fmt.Println(f)
}
```

### Java 对比

```java
int age = 20;
String name = "Tom";
var city = "Beijing"; // Java 10+

// Java 有自动装箱、隐式 int -> long 等
// Go 必须显式：float64(i)
```

**重要差异：**

- Go **没有** `null`，引用类型零值是 `nil`。
- Go **没有** 泛型以外的「自动类型提升」，转换要写 `T(x)`。
- 未使用的变量/导入会**编译报错**（比 Java 更严格）。

---

## 4. 常量与 iota

### 手敲示例

文件 `playground/04_const.go`：

```go
package main

import "fmt"

const Pi = 3.14159

// iota：常量组内自增枚举（Java 没有直接等价，类似 enum 序号）
const (
	Sunday = iota // 0
	Monday        // 1
	Tuesday       // 2
)

func main() {
	fmt.Println(Pi, Sunday, Monday, Tuesday)
}
```

### Java 对比

```java
public static final double PI = 3.14159;

enum Day { SUNDAY, MONDAY, TUESDAY }
```

Go 常用 `const + iota` 代替简单枚举；复杂枚举仍可用自定义类型 + 常量。

---

## 5. 流程控制

### if

```go
if score := 85; score >= 60 { // if 里可声明局部变量
	fmt.Println("pass")
} else {
	fmt.Println("fail")
}
```

Java 的 `if (int x = 1)` 不允许；Go 允许，且变量只在 if-else 块内有效。

### for（Go 只有 for，没有 while）

文件 `playground/05_loop.go`：

```go
package main

import "fmt"

func main() {
	// 经典三段式
	for i := 0; i < 3; i++ {
		fmt.Println(i)
	}

	// 当 while 用
	n := 3
	for n > 0 {
		fmt.Println(n)
		n--
	}

	// 无限循环
	// for { }

	// range 遍历
	words := []string{"go", "java"}
	for index, value := range words {
		fmt.Println(index, value)
	}
}
```

### switch

```go
switch day := 2; day {
case 1:
	fmt.Println("Mon")
case 2, 3:
	fmt.Println("Tue or Wed")
default:
	fmt.Println("Other")
}

// 无 fallthrough 时自动 break（和 Java switch 默认行为不同，Java 14+ 也改了）
```

---

## 6. 函数

### 手敲示例

文件 `playground/06_func.go`：

```go
package main

import "fmt"

// 多返回值（Java 没有原生支持，通常用 Pair 或对象）
func divide(a, b int) (int, int) {
	quotient := a / b
	remainder := a % b
	return quotient, remainder
}

// 命名返回值
func rectArea(w, h int) (area int) {
	area = w * h
	return // 裸 return，返回 area
}

// 可变参数（类似 Java String... args）
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	q, r := divide(10, 3)
	fmt.Println(q, r)

	fmt.Println(rectArea(4, 5))
	fmt.Println(sum(1, 2, 3, 4))
}
```

### Java 对比

```java
// 只能返回一个值；多个结果要封装
record Result(int q, int r) {}
Result divide(int a, int b) {
    return new Result(a / b, a % b);
}
```

**函数也是一等公民**：可赋值给变量、作为参数传递（类似 Java 8 Lambda，但更轻量）。

```go
add := func(a, b int) int { return a + b }
fmt.Println(add(1, 2))
```

---

## 7. 数组、切片与 Map

### 概念

| Go | Java |
|----|------|
| `[3]int` 数组，长度是类型一部分 | `int[]` |
| `[]int` 切片 slice，动态 | `ArrayList<Integer>` 更接近 |
| `map[string]int` | `HashMap<String, Integer>` |

### 手敲示例

文件 `playground/07_collection.go`：

```go
package main

import "fmt"

func main() {
	// 数组：定长
	var arr [3]int = [3]int{1, 2, 3}

	// 切片：常用
	s := []int{10, 20, 30}
	s = append(s, 40) // 追加

	// 切一段
	part := s[1:3] // [20, 30]

	// map
	m := map[string]int{
		"apple":  5,
		"banana": 3,
	}
	m["orange"] = 8
	value, ok := m["apple"] // ok 表示 key 是否存在
	fmt.Println(arr, s, part, m, value, ok)
}
```

### Java 对比

```java
int[] arr = {1, 2, 3};
List<Integer> list = new ArrayList<>(List.of(10, 20, 30));
list.add(40);

Map<String, Integer> map = new HashMap<>();
map.put("apple", 5);
```

**注意：** Go 的 slice 是引用类型，传参时会共享底层数组；需要拷贝时用 `copy` 或 `append([]T(nil), s...)`。

---

## 8. 结构体：Go 的「类」

### 概念

- Go **没有 class**，用 **`struct`** 聚合字段。
- **没有继承**，用 **组合（embedding）** 和 **接口** 代替。
- 行为通过**带接收者的函数（方法）**挂在 struct 上。

### 手敲示例

文件 `playground/08_struct.go`：

```go
package main

import "fmt"

type Person struct {
	Name string // 大写 = 包外可访问
	age  int    // 小写 = 仅包内
}

func main() {
	p := Person{Name: "John", age: 20}
	fmt.Println(p.Name)

	// 指针访问
	ptr := &p
	ptr.Name = "Jane"
	fmt.Println(p.Name)
}
```

### Java 对比

```java
public class Person {
    public String name;
    private int age;
}
```

| Java class | Go struct |
|------------|-----------|
| 字段 + 方法在一个 class 里 | 字段在 struct，方法在外部用 receiver 绑定 |
| extends 继承 | 嵌入 struct 组合 |
| constructor | 惯例 `NewXxx()` 函数 |

---

## 9. 方法、接收者与构造函数

### 概念

```go
func (p *Person) SetName(name string) { ... }
//    ↑ 接收者：把函数绑定到 Person 上
```

- **值接收者** `(p Person)`：拷贝一份，改不影响原对象。
- **指针接收者** `(p *Person)`：可修改原对象，大 struct 也更高效。

### 手敲示例

文件 `playground/09_method.go`：

```go
package main

import "fmt"

type Person struct {
	name string
	age  int
}

// 构造函数惯例：New + 类型名
func NewPerson(name string, age int) *Person {
	return &Person{name: name, age: age}
}

func (p *Person) SetName(name string) {
	p.name = name
}

func (p *Person) GetName() string {
	return p.name
}

func main() {
	p := NewPerson("John", 20)
	fmt.Println(p.GetName())
	p.SetName("Jane")
	fmt.Println(p.GetName())
}
```

### Java 对比

```java
public class Person {
    private String name;
    public Person(String name, int age) { this.name = name; }
    public void setName(String name) { this.name = name; }
    public String getName() { return name; }
}
```

| Java | Go |
|------|-----|
| `this.name = name` | `p.name = name`（receiver 名自定义） |
| `person.setName()` | `person.SetName()` |
| 实例方法在 class 内 | 方法可在 struct 定义之外 |

**本项目对应代码**（`private/example/example.go`）就是这一模式的实战版。

---

## 10. 指针

### 概念

Go 有指针，但**没有指针运算**（不能 `p++` 遍历内存），比 C 安全，比 Java 更 explicit。

| 语法 | 含义 |
|------|------|
| `&x` | 取地址 |
| `*p` | 解引用 |
| `nil` | 空指针，类似 Java `null` |

### 手敲示例

文件 `playground/10_pointer.go`：

```go
package main

import "fmt"

func addOne(n *int) {
	*n = *n + 1
}

func main() {
	x := 10
	addOne(&x)
	fmt.Println(x) // 11

	var p *int
	fmt.Println(p == nil) // true
}
```

### Java 对比

Java 对象变量本质是引用，但语法上看不出「指针」；Go 用 `*` 和 `&` 显式表达。

**经验法则：**

- 需要修改调用方数据 → 用指针参数或指针 receiver。
- 小 struct 只读 → 值 receiver 即可。
- Go 会自动在 `p.Method()` 时把值转为指针（反之亦然），调用很省心。

---

## 11. 接口与多态

### 概念（与 Java 最大差异之一）

- Go 接口是**隐式实现**：只要类型有对应方法，就满足接口，**无需 `implements`**。
- 接口通常很小（1～3 个方法），组合使用。

### 手敲示例

文件 `playground/11_interface.go`：

```go
package main

import "fmt"

// 定义接口
type Speaker interface {
	Speak() string
}

type Dog struct{}
type Cat struct{}

func (Dog) Speak() string { return "Woof" }
func (Cat) Speak() string { return "Meow" }

func say(s Speaker) {
	fmt.Println(s.Speak())
}

func main() {
	say(Dog{})
	say(Cat{})
}
```

### Java 对比

```java
interface Speaker {
    String speak();
}
class Dog implements Speaker {
    public String speak() { return "Woof"; }
}
// 必须显式 implements
```

**空接口 `interface{}`**（Go 1.18+ 也常用 `any`）类似 Java `Object`，可装任意类型：

```go
var x any = 42
x = "hello"
```

---

## 12. 错误处理

### 概念

Go **没有 checked exception**，也**不用 try-catch 处理普通业务错误**。

惯用法：函数返回 `(result, error)`，调用方判断 `err != nil`。

### 手敲示例

文件 `playground/12_error.go`：

```go
package main

import (
	"errors"
	"fmt"
)

func findUser(id int) (string, error) {
	if id <= 0 {
		return "", errors.New("invalid id")
	}
	return "Alice", nil
}

func main() {
	name, err := findUser(0)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("user:", name)
}
```

### Java 对比

```java
String findUser(int id) throws IllegalArgumentException {
    if (id <= 0) throw new IllegalArgumentException("invalid id");
    return "Alice";
}

try {
    String name = findUser(0);
} catch (IllegalArgumentException e) {
    System.out.println("error: " + e.getMessage());
}
```

| Java | Go |
|------|-----|
| Exception 体系 | `error` 接口 |
| try-catch-finally | `if err != nil { ... }` |
| checked exception | 无 |

自定义错误：

```go
type MyError struct {
	Code int
	Msg  string
}

func (e *MyError) Error() string {
	return fmt.Sprintf("code=%d, msg=%s", e.Code, e.Msg)
}
```

---

## 13. defer、panic、recover

### defer

函数返回前执行，常用于**关闭资源**（类似 Java try-with-resources 的简化版）。

```go
func readFile() error {
	f, err := os.Open("a.txt")
	if err != nil {
		return err
	}
	defer f.Close() // 函数结束前一定会调用

	// 使用 f ...
	return nil
}
```

多个 `defer` **后进先出（栈）**。

### panic / recover

- `panic`：类似抛出未捕获异常，程序通常不应在正常逻辑里滥用。
- `recover`：在 `defer` 里捕获 panic，类似 catch，但**仅用于框架级兜底**。

日常业务错误用 `error`，不要用 `panic`。

---

## 14. 并发：goroutine 与 channel

### 概念

| Java | Go |
|------|-----|
| `Thread` / 线程池 | **goroutine**：轻量协程，`go func()` 启动 |
| `BlockingQueue` 等 | **channel**：类型安全的管道 |
| `synchronized` / `Lock` | `sync.Mutex` / `sync.WaitGroup` |

### 手敲示例

文件 `playground/14_concurrent.go`：

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			fmt.Println("worker", n)
		}(i) // 注意：要把 i 作为参数传入，避免闭包陷阱
	}

	wg.Wait()
	fmt.Println("done")
}
```

Channel 简例：

```go
ch := make(chan int, 2) // 缓冲大小 2
ch <- 1
ch <- 2
fmt.Println(<-ch)
fmt.Println(<-ch)
```

**Java 转 Go 必记：** 不要按「一个请求一个线程」的思路写；Go 鼓励大量 goroutine + channel 通信。

---

## 15. JSON 序列化

### 手敲示例

文件 `playground/15_json.go`：

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name string `json:"name"` // 结构体 tag
	Age  int    `json:"age"`
}

func main() {
	p := Person{Name: "John", Age: 20}

	data, err := json.Marshal(p)
	if err != nil {
		fmt.Println("marshal error:", err)
		return
	}
	fmt.Println(string(data)) // {"name":"John","age":20}

	var p2 Person
	err = json.Unmarshal(data, &p2) // 必须传指针
	if err != nil {
		fmt.Println("unmarshal error:", err)
		return
	}
	fmt.Println(p2)
}
```

### Java 对比

类似 Jackson / Gson：

```java
ObjectMapper mapper = new ObjectMapper();
String json = mapper.writeValueAsString(person);
Person p2 = mapper.readValue(json, Person.class);
```

**注意：**

- 导出字段首字母必须**大写**，否则 JSON 包访问不到。
- `Unmarshal` 第二个参数必须是**指针** `&p2`。
- 小写字段可通过同包函数间接处理，但 JSON 标准写法是用大写字段 + tag。

---

## 16. 常用标准库速查

| 包 | 作用 | Java 近似 |
|----|------|-----------|
| `fmt` | 打印、格式化 | `System.out` + `String.format` |
| `strings` | 字符串处理 | `String` 方法 + Apache Commons |
| `strconv` | 字符串 ↔ 数字 | `Integer.parseInt` |
| `os` | 文件、环境变量 | `java.io` + `System.getenv` |
| `io` / `bufio` | 流式读写 | `InputStream` / `BufferedReader` |
| `time` | 时间 | `java.time` |
| `net/http` | HTTP 客户端/服务端 | Spring MVC / HttpClient |
| `encoding/json` | JSON | Jackson |
| `sync` | 锁、WaitGroup | `synchronized` / `CountDownLatch` |
| `context` | 超时、取消 | 无直接对应，类似 CompletableFuture cancel |
| `errors` | 错误判断 | Exception 工具 |
| `log` / `log/slog` | 日志 | SLF4J |

查文档：https://pkg.go.dev/std

本地命令：

```bash
go doc fmt.Println
```

---

## 17. Java ↔ Go 对照表

| 特性 | Java | Go |
|------|------|-----|
| 入口 | `public static void main` | `func main()` in `package main` |
| 类 | `class` | `struct` + 方法 |
| 继承 | `extends` | 组合 embedding |
| 接口 | `implements` | **隐式实现** |
| 泛型 | 早就有 | Go 1.18+ 有泛型 |
| 空值 | `null` | `nil` |
| 异常 | try-catch | 多返回值 `error` |
| 可见性 | public/private | **首字母大小写** |
| 模块 | Maven/Gradle | go mod |
| 线程 | Thread | goroutine |
| GC | 有 | 有 |
| 分号 | 要 | 不要 |

---

## 推荐练习路线（按顺序手敲）

1. `01_hello.go` — 跑通环境  
2. `03_vars.go` — 变量与类型  
3. `06_func.go` — 多返回值  
4. `07_collection.go` — slice 和 map  
5. `09_method.go` — struct + 方法 + New 函数  
6. `11_interface.go` — 接口多态  
7. `12_error.go` — error 处理  
8. `15_json.go` — JSON  
9. 把 `private/example` 包和 `main.go` 串起来（你当前项目）  
10. `14_concurrent.go` — 入门并发  

---

## 运行本仓库示例

```bash
cd private
go run .
```

模块 import 路径为 `private/example` 时，`go.mod` 第一行应为：

```
module private
```

---

## 常见编译错误（Java 开发者易踩）

| 错误 | 原因 | 解决 |
|------|------|------|
| `undefined: xxx` | 小写未导出 | 改为大写或同包访问 |
| `imported and not used` | 导入未使用 | 删除 import 或使用 |
| `declared and not used` | 变量未使用 | 使用或改为 `_` 丢弃 |
| `cannot refer to unexported field` | 跨包访问小写字段 | 提供 Getter 或改大写 |
| JSON 输出 `{}` | 字段小写 | 字段改大写 + json tag |

---

> 学完本文后，建议继续阅读：
> - **Effective Go**（官方）https://go.dev/doc/effective_go
> - [Go并发教程-从Java转Go.md](./Go并发教程-从Java转Go.md) — goroutine、channel、context 系统深入
> - [Go Web入门教程-从Java转Go.md](./Go%20Web入门教程-从Java转Go.md) — net/http、REST、中间件、优雅关闭
> - 用 Go 写一个小 CLI 或 HTTP API，把 error、interface、并发练熟

祝学习顺利 🎯
