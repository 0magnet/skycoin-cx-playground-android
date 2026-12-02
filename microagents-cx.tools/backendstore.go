// Command backendstore is the memoizing model backend of the micro agent
// replay rig. It stores each model response under the SHA-256 of the exact
// request bytes in a bbolt file.
//
//	backendstore serve -store F -mode record|replay [-upstream URL]
//	backendstore stub
//	backendstore post -url URL -body FILE
//	backendstore head -url URL
//	backendstore list -store F
//	backendstore stop -url URL
//	backendstore listdir -root DIR
//	backendstore import -tape F -store F
//	backendstore tool -name run_cx|check -input F -cx CX -spiffs DIR -checks DIR -task TASK
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	bolt "go.etcd.io/bbolt"
)

var (
	responsesBucket = []byte("responses")
	statusesBucket  = []byte("statuses")
	requestsBucket  = []byte("requests")
)

const stopPath = "/backendstore/stop"

func backendstoreMain() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "serve":
		err = runServe(os.Args[2:])
	case "stub":
		err = runStub(os.Args[2:])
	case "post":
		err = runPost(os.Args[2:])
	case "head":
		err = runHead(os.Args[2:])
	case "list":
		err = runList(os.Args[2:])
	case "stop":
		err = runStop(os.Args[2:])
	case "listdir":
		err = runListDir(os.Args[2:])
	case "import":
		err = runImport(os.Args[2:])
	case "tool":
		err = runTool(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "backendstore:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: backendstore serve|stub|post|head|list|stop|listdir|import|tool [flags]")
	os.Exit(2)
}

// RequestHash is the hex SHA-256 of a request's bytes, the tag of the stub's
// replies.
func RequestHash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// memoServer answers the model requests of a port. With memo it keeps each
// reply in db under StoreKey, and in replay it answers from db alone.
// Without memo it forwards every request and keeps nothing.
type memoServer struct {
	db          *bolt.DB
	memo        bool
	replay      bool
	provider    string
	model       string
	cache       bool
	maxTokens   int
	reasoning   json.RawMessage
	upstream    string
	apiKey      string
	apiVersion  string
	missMu      sync.Mutex
	missedKeys  []string
	stopChannel chan struct{}
	log         *serveLog
}

// forward sends a request to the provider, with the model of -model when
// one is set and a cache breakpoint on the system prompt with -cache. Only
// this copy changes, the store and the tape keep the port's request.
func (s *memoServer) forward(body []byte) (int, []byte, error) {
	var err error
	if s.model != "" {
		if body, err = requestModelSet(body, s.model); err != nil {
			return 0, nil, err
		}
	}
	if s.maxTokens > 0 || s.reasoning != nil {
		if body, err = requestLimitsSet(body, s.maxTokens, s.reasoning); err != nil {
			return 0, nil, err
		}
	}
	if s.cache && s.provider == ProviderAnthropic {
		if body, err = requestCacheMark(body); err != nil {
			return 0, nil, err
		}
	}
	return providerForward(s.provider, s.upstream, s.apiKey, s.apiVersion, body)
}

// keyOf is the store key of a request: its provider, the model it goes to
// and its bytes.
func (s *memoServer) keyOf(body []byte) string {
	model := s.model
	if model == "" {
		model = RequestModel(body)
	}
	return StoreKey(s.provider, model, body)
}

func (s *memoServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == stopPath {
		w.WriteHeader(http.StatusOK)
		close(s.stopChannel)
		return
	}
	arrival := time.Now()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	body, stream, err := requestStreamStrip(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	status, response, errStatus, err := s.answer(body)
	if err != nil {
		http.Error(w, err.Error(), errStatus)
		return
	}
	if err := s.log.roundWrite("http://"+r.Host+r.URL.Path, body, status, response, arrival); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if stream && status == http.StatusOK {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(status)
		err = anthropicReplyEventsWrite(w, response)
	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, err = w.Write(response)
	}
	s.log.replyEnd(err)
}

// answer is the reply to a request, from the store or the provider, or the
// HTTP status of the error that kept it from one.
func (s *memoServer) answer(body []byte) (int, []byte, int, error) {
	if !s.memo {
		status, response, err := s.forward(body)
		return status, response, http.StatusBadGateway, err
	}
	key := s.keyOf(body)
	status, response, found, err := s.lookup(key)
	if err != nil {
		return 0, nil, http.StatusInternalServerError, err
	}
	if found {
		return status, response, 0, nil
	}
	if s.replay {
		s.missMu.Lock()
		s.missedKeys = append(s.missedKeys, key)
		s.missMu.Unlock()
		fmt.Fprintf(os.Stderr, "backendstore: replay miss %s (%d request bytes)\n", key, len(body))
		return 0, nil, http.StatusBadGateway, errors.New("backendstore: replay miss " + key)
	}
	if status, response, err = s.forward(body); err != nil {
		return 0, nil, http.StatusBadGateway, err
	}
	if err := s.store(key, body, status, response); err != nil {
		return 0, nil, http.StatusInternalServerError, err
	}
	return status, response, 0, nil
}

func (s *memoServer) lookup(key string) (int, []byte, bool, error) {
	var status int
	var response []byte
	err := s.db.View(func(tx *bolt.Tx) error {
		responses := tx.Bucket(responsesBucket)
		statuses := tx.Bucket(statusesBucket)
		if responses == nil || statuses == nil {
			return nil
		}
		stored := responses.Get([]byte(key))
		if stored == nil {
			return nil
		}
		response = append([]byte(nil), stored...)
		code, err := strconv.Atoi(string(statuses.Get([]byte(key))))
		status = code
		return err
	})
	return status, response, response != nil, err
}

func (s *memoServer) store(key string, request []byte, status int, response []byte) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		for name, value := range map[string][]byte{
			string(responsesBucket): response,
			string(statusesBucket):  []byte(strconv.Itoa(status)),
			string(requestsBucket):  request,
		} {
			bucket, err := tx.CreateBucketIfNotExists([]byte(name))
			if err != nil {
				return err
			}
			if err := bucket.Put([]byte(key), value); err != nil {
				return err
			}
		}
		return nil
	})
}

// listenAndWrite listens on address and writes the URL of the listener to
// addressFile, so a runner can pass port 0 and learn the port.
func listenAndWrite(address, addressFile string) (net.Listener, error) {
	ln, err := net.Listen("tcp", address)
	if err != nil {
		return nil, err
	}
	if addressFile != "" {
		url := "http://" + ln.Addr().String()
		if err := os.WriteFile(addressFile+".tmp", []byte(url+"\n"), 0o644); err != nil {
			return nil, err
		}
		if err := os.Rename(addressFile+".tmp", addressFile); err != nil {
			return nil, err
		}
	}
	return ln, nil
}

func serveUntilStop(ln net.Listener, handler http.Handler, stop chan struct{}) error {
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	errs := make(chan error, 1)
	go func() { errs <- server.Serve(ln) }()
	select {
	case err := <-errs:
		return err
	case <-stop:
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return server.Shutdown(ctx)
}

func runServe(args []string) error {
	flags := flag.NewFlagSet("serve", flag.ExitOnError)
	storePath := flags.String("store", "", "bbolt store file, not used with -memo=false")
	mode := flags.String("mode", "replay", "record or replay, with -memo")
	memo := flags.Bool("memo", true, "keep each reply in -store and answer from it; false forwards every request live and keeps nothing")
	provider := flags.String("provider", ProviderAnthropic, "API of -upstream: anthropic (Messages), openai (chat completions, also Ollama and llama.cpp) or openrouter (chat completions)")
	model := flags.String("model", "", "model every request goes to, instead of the one the port names")
	cache := flags.Bool("cache", true, "anthropic provider: mark the system prompt of each forwarded request for prompt caching; the store and the tape keep the request unmarked")
	address := flags.String("listen", "127.0.0.1:0", "listen address")
	maxTokens := flags.Int("max-tokens", 0, "max_tokens of every forwarded request instead of the port's, 0 keeps the port's; the store and the tape keep the port's request")
	reasoning := flags.String("reasoning", "default", "openrouter provider: off or low sets the reasoning field of every forwarded request, default sends none")
	addressFile := flags.String("address-file", "", "file that receives the server URL once it listens")
	upstream := flags.String("upstream", "", "URL of the provider's API that a live request goes to, e.g. "+ProviderDefaultUpstream[ProviderAnthropic]+", "+ProviderDefaultUpstream[ProviderOpenAI]+" or "+ProviderDefaultUpstream[ProviderOpenRouter])
	apiKeyEnv := flags.String("api-key-env", "ANTHROPIC_API_KEY", "environment variable holding the provider's API key, none for a local server; OPENROUTER_API_KEY by default for openrouter")
	apiVersion := flags.String("api-version", "2023-06-01", "anthropic-version header sent to the anthropic provider")
	tapePath := flags.String("tape", "", "file that receives a net-request and a net-reply tape record per request, for a client that writes no tape")
	metricsPath := flags.String("metrics", "", "file that receives the round times of the requests in the codingbench metrics format")
	flags.Parse(args)
	if _, known := ProviderDefaultUpstream[*provider]; !known {
		return fmt.Errorf("unknown provider %q, want %s, %s or %s", *provider, ProviderAnthropic, ProviderOpenAI, ProviderOpenRouter)
	}
	reasoningField, err := ReasoningJSON(*reasoning)
	if err != nil {
		return err
	}
	if reasoningField != nil && *provider != ProviderOpenRouter {
		return errors.New("-reasoning off or low needs -provider openrouter")
	}
	keySet := false
	flags.Visit(func(f *flag.Flag) { keySet = keySet || f.Name == "api-key-env" })
	if *provider == ProviderOpenRouter && !keySet {
		*apiKeyEnv = "OPENROUTER_API_KEY"
	}
	server := &memoServer{
		memo:        *memo,
		provider:    *provider,
		model:       *model,
		cache:       *cache,
		maxTokens:   *maxTokens,
		reasoning:   reasoningField,
		upstream:    *upstream,
		apiKey:      os.Getenv(*apiKeyEnv),
		apiVersion:  *apiVersion,
		stopChannel: make(chan struct{}),
		log:         serveLogStart(*tapePath, *metricsPath),
	}
	if *memo {
		if *storePath == "" {
			return errors.New("serve needs -store, or -memo=false")
		}
		if *mode != "record" && *mode != "replay" {
			return fmt.Errorf("unknown mode %q", *mode)
		}
		server.replay = *mode == "replay"
		if server.replay {
			if _, err := os.Stat(*storePath); err != nil {
				return err
			}
		}
		db, err := bolt.Open(*storePath, 0o644, &bolt.Options{Timeout: 5 * time.Second, ReadOnly: server.replay})
		if err != nil {
			return err
		}
		defer db.Close()
		server.db = db
	} else if *storePath != "" {
		return errors.New("-memo=false keeps no store and forwards every request, so it takes no -store")
	}
	ln, err := listenAndWrite(*address, *addressFile)
	if err != nil {
		return err
	}
	if err := serveUntilStop(ln, server, server.stopChannel); err != nil {
		return err
	}
	if err := server.log.finish(); err != nil {
		return err
	}
	if len(server.missedKeys) > 0 {
		return fmt.Errorf("%d replay misses", len(server.missedKeys))
	}
	return nil
}

func runPost(args []string) error {
	flags := flag.NewFlagSet("post", flag.ExitOnError)
	url := flags.String("url", "", "URL to post to")
	bodyPath := flags.String("body", "", "file holding the request body")
	flags.Parse(args)
	body, err := os.ReadFile(*bodyPath)
	if err != nil {
		return err
	}
	resp, err := http.Post(*url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	response, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	fmt.Printf("%d\n", resp.StatusCode)
	os.Stdout.Write(response)
	return nil
}

func runStop(args []string) error {
	flags := flag.NewFlagSet("stop", flag.ExitOnError)
	url := flags.String("url", "", "server URL")
	flags.Parse(args)
	resp, err := http.Post(strings.TrimSuffix(*url, "/")+stopPath, "text/plain", nil)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func runList(args []string) error {
	flags := flag.NewFlagSet("list", flag.ExitOnError)
	storePath := flags.String("store", "", "bbolt store file")
	flags.Parse(args)
	db, err := bolt.Open(*storePath, 0o644, &bolt.Options{Timeout: 5 * time.Second, ReadOnly: true})
	if err != nil {
		return err
	}
	defer db.Close()
	return db.View(func(tx *bolt.Tx) error {
		responses := tx.Bucket(responsesBucket)
		if responses == nil {
			return nil
		}
		statuses := tx.Bucket(statusesBucket)
		requests := tx.Bucket(requestsBucket)
		var keys []string
		responses.ForEach(func(k, _ []byte) error {
			keys = append(keys, string(k))
			return nil
		})
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Printf("%s status=%s request=%d response=%d\n", k,
				statuses.Get([]byte(k)), len(requests.Get([]byte(k))), len(responses.Get([]byte(k))))
		}
		return nil
	})
}

// The stub is a deterministic stand in for a real model. Its reply depends
// only on the request bytes, so a recording made against it is repeatable.

type stubContentBlock struct {
	Type  string          `json:"type"`
	Text  string          `json:"text,omitempty"`
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`
}

type stubReply struct {
	ID         string             `json:"id"`
	Type       string             `json:"type"`
	Role       string             `json:"role"`
	Model      string             `json:"model"`
	Content    []stubContentBlock `json:"content"`
	StopReason string             `json:"stop_reason"`
	Usage      *anthropicUsage    `json:"usage,omitempty"`
}

type stubRequest struct {
	Model    string `json:"model"`
	Messages []struct {
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	} `json:"messages"`
}

// StubReplyFor builds the stub reply to an Anthropic Messages request body
// and its HTTP status.
func StubReplyFor(body []byte) (int, []byte, error) {
	var req stubRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return 0, nil, err
	}
	if len(req.Messages) == 0 {
		return 0, nil, errors.New("no messages")
	}
	tag := RequestHash(body)[:12]
	reply := stubReply{ID: "msg_stub_" + tag, Type: "message", Role: "assistant", Model: req.Model, StopReason: "end_turn"}
	last := req.Messages[len(req.Messages)-1]

	text, found := stubUserText(last.Content)
	if !found {
		results, err := toolResults(last.Content)
		if err != nil {
			return 0, nil, err
		}
		directives := stubNextStep(req.Messages, results)
		if status, raw, found := stubRawDirective(directives); found {
			return status, raw, nil
		}
		if calls := stubToolDirectives(directives, tag); len(calls) > 0 {
			reply.StopReason = "tool_use"
			reply.Content = append([]stubContentBlock{{Type: "text", Text: "Next step."}}, calls...)
			return stubReplyMarshal(body, reply)
		}
		if say, found := stubSayDirective(directives); found {
			reply.Content = []stubContentBlock{{Type: "text", Text: say}}
			return stubReplyMarshal(body, reply)
		}
		reply.Content = []stubContentBlock{{Type: "text", Text: fmt.Sprintf(
			"Stub %s: the tools returned %d result(s):\n%s", tag, len(results), strings.Join(results, "\n---\n"))}}
		return stubReplyMarshal(body, reply)
	}
	text, _, _ = strings.Cut(text, stepSeparator)

	if status, raw, found := stubRawDirective(text); found {
		return status, raw, nil
	}

	if say, found := stubSayDirective(text); found {
		reply.Content = []stubContentBlock{{Type: "text", Text: say}}
		return stubReplyMarshal(body, reply)
	}

	if status, found := stubStatusDirective(text); found {
		return marshalStub(status, stubError{Type: "error", Error: stubErrorDetail{Type: "overloaded_error", Message: fmt.Sprintf("Stub %s: status %d", tag, status)}})
	}
	calls := stubToolDirectives(text, tag)
	if len(calls) > 0 {
		reply.StopReason = "tool_use"
		reply.Content = append([]stubContentBlock{{Type: "text", Text: "Let me check."}}, calls...)
		return stubReplyMarshal(body, reply)
	}

	lower := strings.ToLower(text)
	if strings.Contains(lower, "time") {
		calls = append(calls, stubContentBlock{Type: "tool_use", ID: "toolu_" + tag + "_time", Name: "get_current_time", Input: json.RawMessage(`{}`)})
	}
	if i := strings.Index(text, "/spiffs/"); i >= 0 {
		path := strings.FieldsFunc(text[i:], func(r rune) bool { return r == ' ' || r == '\n' || r == '?' || r == ',' })[0]
		calls = append(calls, stubContentBlock{Type: "tool_use", ID: "toolu_" + tag + "_read", Name: "read_file", Input: pathInput(path)})
	}
	if len(calls) > 0 {
		reply.StopReason = "tool_use"
		reply.Content = append([]stubContentBlock{{Type: "text", Text: "Let me check."}}, calls...)
		return stubReplyMarshal(body, reply)
	}
	reply.Content = []stubContentBlock{{Type: "text", Text: fmt.Sprintf(
		"Stub %s: you said \"%s\". I see %d message(s) in this conversation.", tag, text, len(req.Messages))}}
	return stubReplyMarshal(body, reply)
}

// stepSeparator splits the directives of a message into model steps. The
// stub answers the message with the tools of step 1, the results of those
// tools with the tools of step 2, and so on, then with its summary text.
const stepSeparator = "[[then]]"

func toolResults(content json.RawMessage) ([]string, error) {
	var blocks []struct {
		Type    string          `json:"type"`
		Content json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(content, &blocks); err != nil {
		return nil, err
	}
	var results []string
	for _, b := range blocks {
		if b.Type == "tool_result" {
			results = append(results, toolResultText(b.Content))
		}
	}
	return results, nil
}

// stubUserText is the text of a user message whose content is a string, or
// only text blocks as pi sends it. A message with tool results has none.
func stubUserText(content json.RawMessage) (string, bool) {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return text, true
	}
	var blocks []anthropicBlock
	if json.Unmarshal(content, &blocks) != nil || len(blocks) == 0 {
		return "", false
	}
	var parts []string
	for _, b := range blocks {
		if b.Type != "text" {
			return "", false
		}
		parts = append(parts, b.Text)
	}
	return strings.Join(parts, "\n"), true
}

// stubSayDirective finds "[[say TEXT]]" in the directives of a step. The
// stub then answers with TEXT as its final reply. TEXT runs to the last "]]".
func stubSayDirective(text string) (string, bool) {
	i := strings.Index(text, "[[say ")
	if i < 0 {
		return "", false
	}
	rest := text[i+len("[[say "):]
	end := strings.LastIndex(rest, "]]")
	if end < 0 {
		return "", false
	}
	return rest[:end], true
}

// stubNextStep returns the directives of the next step of the last user
// text message, or "" when that message has no further step. In a step,
// "{{result N}}" is replaced by result N of the previous step, escaped for
// use inside a JSON string, so a later step can depend on an earlier one.
func stubNextStep(messages []struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}, results []string) string {
	step := 0
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role != "user" {
			continue
		}
		text, found := stubUserText(messages[i].Content)
		if !found {
			step++
			continue
		}
		steps := strings.Split(text, stepSeparator)
		if step >= len(steps) {
			return ""
		}
		directives := steps[step]
		for n := len(results); n >= 1; n-- {
			escaped, _ := json.Marshal(results[n-1])
			directives = strings.ReplaceAll(directives, fmt.Sprintf("{{result %d}}", n), string(escaped[1:len(escaped)-1]))
		}
		return directives
	}
	return ""
}

func pathInput(path string) json.RawMessage {
	input, _ := json.Marshal(map[string]string{"path": path})
	return input
}

func marshalStub(status int, reply any) (int, []byte, error) {
	encoded, err := json.Marshal(reply)
	return status, encoded, err
}

// stubServer serves the stub in the request and reply format of a provider.
type stubServer struct {
	format      string
	headFile    string
	stopChannel chan struct{}
}

func (s *stubServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == stopPath {
		w.WriteHeader(http.StatusOK)
		close(s.stopChannel)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if reply, found := stubHeadDirective(body); found && s.headFile != "" {
		if err := os.WriteFile(s.headFile, []byte(reply), 0o644); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	status, reply, err := StubReplyInFormat(s.format, body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(reply)
}

func runStub(args []string) error {
	flags := flag.NewFlagSet("stub", flag.ExitOnError)
	address := flags.String("listen", "127.0.0.1:0", "listen address")
	addressFile := flags.String("address-file", "", "file that receives the server URL once it listens")
	format := flags.String("format", ProviderAnthropic, "request and reply format of the stub: anthropic or openai")
	headFile := flags.String("head-file", "", "file that receives what backendstore head prints for a [[head ...]] directive")
	flags.Parse(args)
	ln, err := listenAndWrite(*address, *addressFile)
	if err != nil {
		return err
	}
	if _, known := ProviderDefaultUpstream[*format]; !known {
		return fmt.Errorf("unknown format %q", *format)
	}
	server := &stubServer{format: *format, headFile: *headFile, stopChannel: make(chan struct{})}
	return serveUntilStop(ln, server, server.stopChannel)
}

// runHead sends a HEAD request and prints "ok" and the Date header on two
// lines, or "error" when the request fails. When head-reply.txt exists in
// the working folder it prints that file instead, which the stub writes
// for a [[head ...]] directive. It is the live side of the
// net-head wrapper, which a port uses for the HTTP Date clock fallback.
func runHead(args []string) error {
	flags := flag.NewFlagSet("head", flag.ExitOnError)
	url := flags.String("url", "", "URL to send HEAD to")
	flags.Parse(args)
	if reply, err := os.ReadFile(headReplyFile); err == nil {
		os.Stdout.Write(reply)
		return nil
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Head(*url)
	if err != nil {
		fmt.Println("error")
		return nil
	}
	resp.Body.Close()
	fmt.Printf("ok\n%s", resp.Header.Get("Date"))
	return nil
}

type stubErrorDetail struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

type stubError struct {
	Type  string          `json:"type"`
	Error stubErrorDetail `json:"error"`
}

// stubStatusDirective finds "[[status N]]" in a message. The stub then
// answers with HTTP status N and an Anthropic error body.
func stubStatusDirective(text string) (int, bool) {
	i := strings.Index(text, "[[status ")
	if i < 0 {
		return 0, false
	}
	rest := text[i+len("[[status "):]
	end := strings.Index(rest, "]]")
	if end < 0 {
		return 0, false
	}
	status, err := strconv.Atoi(rest[:end])
	if err != nil || status < 100 || status > 599 {
		return 0, false
	}
	return status, true
}

// stubToolDirectives turns each "[[tool NAME JSON]]" in a message into a
// tool_use block, so a test can make the stub call any tool of any agent.
func stubToolDirectives(text, tag string) []stubContentBlock {
	var calls []stubContentBlock
	rest := text
	for {
		i := strings.Index(rest, "[[tool ")
		if i < 0 {
			return calls
		}
		rest = rest[i+len("[[tool "):]
		end := strings.Index(rest, "]]")
		if end < 0 {
			return calls
		}
		directive := rest[:end]
		rest = rest[end+2:]
		name, input, _ := strings.Cut(directive, " ")
		if input == "" {
			input = "{}"
		}
		var compact bytes.Buffer
		if json.Compact(&compact, []byte(input)) != nil {
			continue
		}
		calls = append(calls, stubContentBlock{Type: "tool_use", ID: fmt.Sprintf("toolu_%s_%d", tag, len(calls)+1), Name: name, Input: json.RawMessage(compact.Bytes())})
	}
}

// runListDir prints the regular files under root, recursively, as paths
// relative to root, one per line in byte order. SPIFFS has no directories,
// only names with slashes in them, so this is the listing a device shows.
// The port's dir-list wrapper and the C harness's readdir shim use it.
func runListDir(args []string) error {
	flags := flag.NewFlagSet("listdir", flag.ExitOnError)
	root := flags.String("root", "spiffs", "directory to list")
	flags.Parse(args)
	names, err := listFiles(*root)
	if err != nil {
		return err
	}
	for _, name := range names {
		fmt.Println(name)
	}
	return nil
}

func listFiles(root string) ([]string, error) {
	var names []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			names = append(names, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(names)
	return names, err
}

// runImport fills a store from the net-request and net-reply records of a
// tape. A port in record mode writes those records for exactly the requests
// the record store saw, so the result answers the same requests.
func runImport(args []string) error {
	flags := flag.NewFlagSet("import", flag.ExitOnError)
	tapePath := flags.String("tape", "tape.txt", "tape file")
	storePath := flags.String("store", "store.bolt", "bbolt store file to create")
	provider := flags.String("provider", ProviderAnthropic, "provider the tape was recorded with, part of the store key")
	model := flags.String("model", "", "model the tape was recorded with when serve had -model, part of the store key")
	flags.Parse(args)
	tape, err := os.ReadFile(*tapePath)
	if err != nil {
		return err
	}
	db, err := bolt.Open(*storePath, 0o644, &bolt.Options{Timeout: 5 * time.Second})
	if err != nil {
		return err
	}
	defer db.Close()
	s := &memoServer{db: db, provider: *provider, model: *model}
	var request []byte
	for _, line := range strings.Split(string(tape), "\n") {
		fields := strings.Split(line, "\t")
		switch {
		case fields[0] == "net-request" && len(fields) == 3:
			request = []byte(TapeUnescape(fields[2]))
		case fields[0] == "net-reply" && len(fields) == 3 && request != nil:
			status, err := strconv.Atoi(fields[1])
			if err != nil {
				return err
			}
			if err := s.store(s.keyOf(request), request, status, []byte(TapeUnescape(fields[2]))); err != nil {
				return err
			}
			request = nil
		}
	}
	return nil
}

// TapeUnescape undoes the \n, \t, \r and \\ escapes of a tape field.
func TapeUnescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			default:
				b.WriteByte(s[i])
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// stubRawDirective finds "[[raw N BODY]]" in the directives of a step. The
// stub then answers with HTTP status N and BODY as it is, which need not be
// valid JSON. BODY runs to the last "]]" of the step.
func stubRawDirective(text string) (int, []byte, bool) {
	i := strings.Index(text, "[[raw ")
	if i < 0 {
		return 0, nil, false
	}
	rest := text[i+len("[[raw "):]
	end := strings.LastIndex(rest, "]]")
	if end < 0 {
		return 0, nil, false
	}
	code, body, _ := strings.Cut(rest[:end], " ")
	status, err := strconv.Atoi(code)
	if err != nil || status < 100 || status > 599 {
		return 0, nil, false
	}
	return status, []byte(body), true
}

// headReplyFile is the file in the working folder that backendstore head
// answers from when it exists, instead of sending the request.
const headReplyFile = "head-reply.txt"

// stubHeadDirective finds the last "[[head ok DATE]]" or "[[head error]]"
// in a request body and returns what backendstore head prints for it. DATE
// must hold no quote or backslash, since it is read from the JSON text.
func stubHeadDirective(body []byte) (string, bool) {
	text := string(body)
	i := strings.LastIndex(text, "[[head ")
	if i < 0 {
		return "", false
	}
	rest := text[i+len("[[head "):]
	end := strings.Index(rest, "]]")
	if end < 0 {
		return "", false
	}
	outcome, date, _ := strings.Cut(rest[:end], " ")
	switch outcome {
	case "ok":
		return "ok\n" + date, true
	case "error":
		return "error\n", true
	}
	return "", false
}

// stubReplyMarshal encodes a 200 reply of the stub with a usage field. The
// stub has no model and no tokenizer, so the counts are an estimate: input
// tokens are ceil(request body bytes / 4) and output tokens are ceil(bytes
// of the reply's content array as JSON / 4). Reports mark them estimated.
func stubReplyMarshal(request []byte, reply stubReply) (int, []byte, error) {
	content, err := json.Marshal(reply.Content)
	if err != nil {
		return 0, nil, err
	}
	reply.Usage = &anthropicUsage{InputTokens: StubTokenEstimate(len(request)), OutputTokens: StubTokenEstimate(len(content))}
	return marshalStub(http.StatusOK, reply)
}

// StubTokenEstimate is the token estimate of the stub, ceil(bytes / 4).
func StubTokenEstimate(bytes int) int {
	return (bytes + 3) / 4
}
