# Go Web 入门专章：从 Java 转 Go（系统深入 · 可手敲）

> 前置：建议先掌握 struct、interface、error、JSON、以及 [Go并发教程-从Java转Go.md](./Go并发教程-从Java转Go.md) 中的 context 章节。
>
> 本文基于标准库 **`net/http`** 系统讲解 Web 开发（不依赖 Gin/Spring），并与 Java Servlet / Spring Boot 对照。
>
> 建议目录：`playground/web/`，按节手敲；最终可整合为一个小 REST 项目。

---

## 目录

1. [Web 模型总览：Java vs Go](#1-web-模型总览java-vs-go)
2. [第一个 HTTP 服务器](#2-第一个-http-服务器)
3. [Handler 与 ServeMux 路由](#3-handler-与-servemux-路由)
4. [Request 与 Response 详解](#4-request-与-response-详解)
5. [JSON REST API：完整 CRUD 示例](#5-json-rest-api完整-crud-示例)
6. [中间件模式](#6-中间件模式)
7. [项目结构与分层](#7-项目结构与分层)
8. [HTTP Client：调用外部 API](#8-http-client调用外部-api)
9. [context、超时与优雅关闭](#9-context超时与优雅关闭)
10. [静态文件与模板](#10-静态文件与模板)
11. [测试 HTTP 接口](#11-测试-http-接口)
12. [安全与生产注意事项](#12-安全与生产注意事项)
13. [与 Spring Boot 对照表](#13-与-spring-boot-对照表)
14. [综合练习：Todo REST 服务](#14-综合练习todo-rest-服务)

---

## 1. Web 模型总览：Java vs Go

### 架构对照

| 层次 | Java（常见） | Go（标准库） |
|------|--------------|--------------|
| 容器 | Tomcat / Jetty | **内置 HTTP Server**（`net/http`） |
| 框架 | Spring Boot、JAX-RS | 标准库即可；第三方 Gin/Echo/Fiber |
| 路由 | `@GetMapping`、Router | `ServeMux`、`HandleFunc` |
| 控制器 | `@RestController` | `Handler` / `HandlerFunc` |
| 依赖注入 | Spring IoC | **无内置 DI**（手动传参或 wire/fx） |
| 中间件 | Filter / Interceptor | 包装 `Handler` 的函数 |
| 启动 | `SpringApplication.run` | `http.ListenAndServe` |

### Go 的设计特点

1. **`Handler` 接口极简**：只有一个方法 `ServeHTTP(w, r)`。
2. **没有注解魔法**：路由、参数、JSON 都是显式代码（第三方框架才提供类似注解的体验）。
3. **一个二进制文件部署**：编译后单 exe，无需 JVM（但也没有 Spring 那样的一站式生态）。

### 模块初始化

```bash
mkdir playground/web && cd playground/web
go mod init webdemo
```

---

## 2. 第一个 HTTP 服务器

### 手敲示例

文件 `playground/web/01_hello_server.go`：

```go
package main

import (
	"fmt"
	"net/http"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, Web!")
}

func main() {
	http.HandleFunc("/", hello)

	fmt.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("server error:", err)
	}
}
```

运行：

```bash
go run 01_hello_server.go
# 浏览器或 curl
curl http://localhost:8080/
```

### Java 对比（Spring Boot）

```java
@RestController
public class HelloController {
    @GetMapping("/")
    public String hello() {
        return "Hello, Web!";
    }
}
// Spring Boot 内嵌 Tomcat，监听 8080
```

Go 标准库相当于 **嵌入式 Tomcat + 最简 Servlet**，没有 Controller 注解，函数即 handler。

### Handler 接口

```go
type Handler interface {
    ServeHTTP(ResponseWriter, *Request)
}
```

`http.HandleFunc` 会把普通函数适配成 `Handler`：

```go
http.HandleFunc("/path", func(w http.ResponseWriter, r *http.Request) { ... })
```

---

## 3. Handler 与 ServeMux 路由

### DefaultServeMux vs 自定义 Mux

`http.HandleFunc` 注册到**全局** `DefaultServeMux`（类似默认路由表）。

生产环境推荐**自定义 Mux**，避免包 init 冲突：

文件 `playground/web/02_mux.go`：

```go
package main

import (
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})

	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id") // Go 1.22+ 路径参数
		fmt.Fprintf(w, "user id=%s\n", id)
	})

	fmt.Println("listening on :8080")
	http.ListenAndServe(":8080", mux)
}
```

测试：

```bash
curl http://localhost:8080/health
curl http://localhost:8080/users/42
```

### Go 1.22+ 路由增强

- 支持 `"GET /path"` 方法绑定
- 支持 `{id}` 路径参数，通过 `r.PathValue("id")` 获取

### Java 对比

```java
@GetMapping("/users/{id}")
public User getUser(@PathVariable String id) { ... }
```

Go 1.22 之前常用第三方路由（Gorilla Mux、Chi）或手动 `strings.Split`；现在标准库已够用。

### 方法不匹配

未注册的方法会 **405 Method Not Allowed**（Go 1.22+ 行为更规范）。

---

## 4. Request 与 Response 详解

### http.Request 常用字段

| 字段/方法 | 含义 | Java 近似 |
|-----------|------|-----------|
| `r.Method` | GET/POST/... | `request.getMethod()` |
| `r.URL.Path` | 路径 | `request.getRequestURI()` |
| `r.URL.Query()` | 查询参数 | `request.getParameter()` |
| `r.Header` | 请求头 | `request.getHeader()` |
| `r.Body` | 请求体 | `request.getInputStream()` |
| `r.Context()` | 请求 context | 无直接对应 |

### http.ResponseWriter

| 方法 | 含义 |
|------|------|
| `Header()` | 设置响应头 |
| `Write([]byte)` | 写 body |
| `WriteHeader(statusCode)` | 设置状态码（只能调一次，且要在 Write 前） |

### 手敲：查询参数与 JSON 请求体

文件 `playground/web/03_request.go`：

```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read body failed", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req LoginRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	fmt.Printf("login user=%s\n", req.Username)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	fmt.Fprintf(w, "search: %s", q)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", login)
	mux.HandleFunc("GET /search", search)
	http.ListenAndServe(":8080", mux)
}
```

测试：

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"123"}'

curl "http://localhost:8080/search?q=go"
```

### 写 JSON 响应的惯用法

```go
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusCreated) // 可选，默认 200
json.NewEncoder(w).Encode(data)
```

---

## 5. JSON REST API：完整 CRUD 示例

### 设计

内存存储 User，提供：

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/users` | 列表 |
| GET | `/users/{id}` | 详情 |
| POST | `/users` | 创建 |
| PUT | `/users/{id}` | 更新 |
| DELETE | `/users/{id}` | 删除 |

### 手敲示例

文件 `playground/web/04_crud.go`：

```go
package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type UserStore struct {
	mu     sync.RWMutex
	users  map[int]User
	nextID int
}

func NewUserStore() *UserStore {
	return &UserStore{
		users:  make(map[int]User),
		nextID: 1,
	}
}

func (s *UserStore) list() []User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]User, 0, len(s.users))
	for _, u := range s.users {
		list = append(list, u)
	}
	return list
}

func (s *UserStore) get(id int) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	return u, ok
}

func (s *UserStore) create(name string) User {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := User{ID: s.nextID, Name: name}
	s.users[u.ID] = u
	s.nextID++
	return u
}

func (s *UserStore) update(id int, name string) (User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[id]
	if !ok {
		return User{}, false
	}
	u.Name = name
	s.users[id] = u
	return u, true
}

func (s *UserStore) delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[id]; !ok {
		return false
	}
	delete(s.users, id)
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func userHandler(store *UserStore) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, store.list())
	})

	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		u, ok := store.get(id)
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, u)
	})

	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		u := store.create(req.Name)
		writeJSON(w, http.StatusCreated, u)
	})

	mux.HandleFunc("PUT /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		u, ok := store.update(id, req.Name)
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, u)
	})

	mux.HandleFunc("DELETE /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		if !store.delete(id) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	return mux
}

func main() {
	store := NewUserStore()
	http.ListenAndServe(":8080", userHandler(store))
}
```

### 测试 CRUD

```bash
curl -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{"name":"Alice"}'
curl http://localhost:8080/users
curl http://localhost:8080/users/1
curl -X PUT http://localhost:8080/users/1 -H "Content-Type: application/json" -d '{"name":"Bob"}'
curl -X DELETE http://localhost:8080/users/1
```

### Java 对比（Spring REST）

```java
@RestController
@RequestMapping("/users")
public class UserController {
    @GetMapping
    public List<User> list() { ... }

    @PostMapping
    public ResponseEntity<User> create(@RequestBody CreateUserRequest req) { ... }
}
```

Go 版没有 `@Autowired`，`store` 通过闭包或 struct handler **手动注入**。

---

## 6. 中间件模式

### 概念

中间件 = 包装 `Handler` 的函数：

```go
type Middleware func(http.Handler) http.Handler
```

类似 Java Servlet **Filter** 或 Spring **HandlerInterceptor**。

### 手敲：日志 + 恢复 panic

文件 `playground/web/05_middleware.go`：

```go
package main

import (
	"log"
	"net/http"
	"time"
)

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Println("panic:", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func chain(h http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}

func hello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("hello"))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", hello)

	handler := chain(mux, recoverPanic, logging)
	http.ListenAndServe(":8080", handler)
}
```

### 执行顺序

请求：`recoverPanic` → `logging` → `hello`  
响应：反向返回

类似 Spring Filter 链的 `doFilter`。

### 常见中间件

- 认证（JWT / Session）
- CORS
- Request ID
- 限流

Go 生态常自己写 10 行包装，或用 Chi/Gin 内置 middleware。

---

## 7. 项目结构与分层

### 推荐的小型 REST 布局

```
todo-api/
├── go.mod
├── cmd/
│   └── server/
│       └── main.go          # 入口，组装依赖
├── internal/
│   ├── handler/
│   │   └── todo_handler.go  # HTTP 层
│   ├── service/
│   │   └── todo_service.go  # 业务逻辑
│   └── store/
│       └── todo_store.go    # 数据访问（内存/DB）
└── go.sum
```

### 与 Java 分层对照

| Go | Java Spring |
|----|-------------|
| `handler` | Controller |
| `service` | Service |
| `store` / `repository` | Repository / DAO |
| `internal/` | 模块私有，包外不可 import（编译器强制） |

### internal 包

`internal/` 下的包**只能被父模块内** import，防止外部依赖实现细节。Java 没有编译器级等价，靠 convention + module-info。

### 依赖方向

```
main → handler → service → store
```

**不要** handler 直接操作数据库；与 Spring 分层原则相同。

---

## 8. HTTP Client：调用外部 API

### 手敲示例

文件 `playground/web/06_client.go`：

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	client := &http.Client{Timeout: 5 * time.Second}

	// GET
	resp, err := client.Get("https://httpbin.org/get?foo=bar")
	if err != nil {
		fmt.Println("get error:", err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println("status:", resp.StatusCode)
	fmt.Println(string(body))

	// POST JSON
	payload, _ := json.Marshal(map[string]string{"name": "Alice"})
	resp2, err := client.Post(
		"https://httpbin.org/post",
		"application/json",
		bytes.NewReader(payload),
	)
	if err != nil {
		fmt.Println("post error:", err)
		return
	}
	defer resp2.Body.Close()
	body2, _ := io.ReadAll(resp2.Body)
	fmt.Println(string(body2))
}
```

### Java 对比

```java
HttpClient client = HttpClient.newHttpClient();
HttpRequest req = HttpRequest.newBuilder()
    .uri(URI.create("https://httpbin.org/get"))
    .GET()
    .build();
HttpResponse<String> resp = client.send(req, BodyHandlers.ofString());
```

### 最佳实践

1. **复用** `http.Client`，不要每次请求 new。
2. 设置 **Timeout**（连接 + 整体）。
3. **必须** `defer resp.Body.Close()`，否则连接泄漏。
4. 生产环境用 `context` 控制单次请求取消。

---

## 9. context、超时与优雅关闭

### 请求级 context

每个 `*http.Request` 带 `r.Context()`，客户端断开连接时会 cancel。

文件 `playground/web/07_context_handler.go`：

```go
func slowHandler(w http.ResponseWriter, r *http.Request) {
	select {
	case <-time.After(5 * time.Second):
		fmt.Fprintln(w, "done")
	case <-r.Context().Done():
		fmt.Println("client cancelled")
	}
}
```

类似 Spring 里监听客户端 abort，但 Go 用 context 统一表达。

### 优雅关闭（Graceful Shutdown）

Java：Spring 注册 shutdown hook。  
Go：`http.Server` + `Shutdown(ctx)`。

文件 `playground/web/08_graceful.go`：

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		fmt.Fprintln(w, "hello")
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		fmt.Println("listening on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Println("listen error:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		fmt.Println("shutdown error:", err)
	}
	fmt.Println("bye")
}
```

Ctrl+C 后：停止接受新连接，等待进行中的请求完成（最多 10 秒）。

---

## 10. 静态文件与模板

### 静态文件

```go
fs := http.FileServer(http.Dir("./static"))
mux.Handle("GET /static/", http.StripPrefix("/static/", fs))
```

类似 Spring `ResourceHandlerRegistry.addResourceHandlers`。

### HTML 模板

```go
import "html/template"

tmpl, _ := template.ParseFiles("views/index.html")
tmpl.Execute(w, data)
```

- 用 `html/template` 而非 `text/template`，自动转义防 XSS。
- Java 对应 Thymeleaf / JSP。

---

## 11. 测试 HTTP 接口

### httptest 包

无需真起端口，内存里测 Handler。

文件 `playground/web/09_handler_test.go`：

```go
package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHello(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	hello(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "Hello, Web!\n" {
		t.Fatalf("unexpected body: %q", rec.Body.String())
	}
}
```

### Java 对比

Spring 用 `MockMvc`：

```java
mockMvc.perform(get("/")).andExpect(status().isOk());
```

Go 的 `httptest.NewRecorder` 即 MockMvc 的 Response 部分。

运行测试：

```bash
go test ./...
```

---

## 12. 安全与生产注意事项

| 主题 | 说明 |
|------|------|
| HTTPS | 前面加 Nginx/Caddy，或 `ListenAndServeTLS` |
| 输入校验 | 不要信任客户端 JSON，校验长度/格式 |
| SQL 注入 | 用 `database/sql` 参数化查询，禁止拼接 SQL |
| XSS | JSON API 风险较低；HTML 用 `html/template` |
| CSRF | 纯 JWT API 常免 CSRF；Cookie Session 要防护 |
| 限流 | 中间件 + token bucket（标准库无内置，需自己或第三方） |
| 日志 | 用 `log/slog` 结构化日志 |
| 配置 | 环境变量 / 配置文件，无 Spring `@Value` 需自己读 |

### 反向代理部署

生产常见：**Nginx → Go 二进制**，Go 监听 `127.0.0.1:8080`。

---

## 13. 与 Spring Boot 对照表

| 功能 | Spring Boot | Go 标准库 |
|------|-------------|-----------|
| 启动 Web | `@SpringBootApplication` | `http.ListenAndServe` |
| 路由 | `@GetMapping` | `HandleFunc("GET /path", ...)` |
| 路径参数 | `@PathVariable` | `r.PathValue("id")` |
| 请求体 | `@RequestBody` | `json.NewDecoder(r.Body).Decode` |
| 响应体 | `@ResponseBody` | `json.NewEncoder(w).Encode` |
| 状态码 | `ResponseEntity` | `w.WriteHeader(code)` |
| 异常处理 | `@ControllerAdvice` | middleware recover + 统一 error handler |
| 过滤器 | `Filter` | middleware 链 |
| 依赖注入 | `@Autowired` | 构造函数手动传依赖 |
| 配置 | `application.yml` | env + flag / viper 等 |
| 热部署 | DevTools | 第三方 air（非标准） |
| Actuator 健康检查 | `/actuator/health` | 自己写 `GET /health` |
| 数据库 | Spring Data JPA | `database/sql` + sqlx/gorm |

### 何时引入 Gin / Echo？

标准库足够写 REST API。需要以下时可考虑第三方框架：

- 更丰富的路由分组
- 内置 middleware 生态
- 参数绑定 validator
- 与 Java Spring「开发效率」对齐

学习路径建议：**先熟练 net/http，再用 Gin**（API 概念可无缝迁移）。

---

## 14. 综合练习：Todo REST 服务

### 需求

实现 Todo API，练习分层 + 中间件 + 测试。

**API：**

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/todos` | 创建 `{ "title": "..." }` |
| GET | `/todos` | 列表 |
| PATCH | `/todos/{id}` | 标记完成 `{ "done": true }` |
| DELETE | `/todos/{id}` | 删除 |

### 建议实现步骤

1. `store/todo_store.go` — 内存 map + mutex
2. `service/todo_service.go` — 校验 title 非空
3. `handler/todo_handler.go` — HTTP 解析与响应
4. `cmd/server/main.go` — 组装 + middleware + graceful shutdown
5. `handler/todo_handler_test.go` — httptest

### 验收命令

```bash
curl -X POST localhost:8080/todos -H "Content-Type: application/json" -d '{"title":"learn go"}'
curl localhost:8080/todos
curl -X PATCH localhost:8080/todos/1 -H "Content-Type: application/json" -d '{"done":true}'
curl -X DELETE localhost:8080/todos/1
```

完成后对比：若你用 Spring 写同样 API 需要哪些注解/类，Go 版各文件对应什么职责。

---

## 学习路线建议

| 顺序 | 文件 | 掌握点 |
|------|------|--------|
| 1 | 01_hello_server | ListenAndServe、HandleFunc |
| 2 | 02_mux | 路由、路径参数 |
| 3 | 03_request | Query、JSON body |
| 4 | 04_crud | REST + mutex store |
| 5 | 05_middleware | Filter 链 |
| 6 | 08_graceful | 优雅关闭 |
| 7 | 09_handler_test | httptest |
| 8 | 综合 Todo | 分层项目 |

---

## 延伸阅读

- [net/http 官方文档](https://pkg.go.dev/net/http)
- [Go Web 编程（中文）](https://github.com/astaxie/build-web-application-with-golang)
- 上一篇：[Go并发教程-从Java转Go.md](./Go并发教程-从Java转Go.md)
- 基础：[Go语法教程-从Java转Go.md](./Go语法教程-从Java转Go.md)

祝学习顺利 🚀
