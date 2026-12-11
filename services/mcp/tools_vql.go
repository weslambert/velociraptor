/*
Velociraptor - Dig Deeper
Copyright (C) 2019-2025 Rapid7 Inc.

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published
by the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.
*/

package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	actions_proto "www.velocidex.com/golang/velociraptor/actions/proto"
	api_proto "www.velocidex.com/golang/velociraptor/api/proto"
	lsp_client "www.velocidex.com/golang/velociraptor/services/lsp/client"
)

// ------------------------------------------------------------ Inputs

type ValidateVQLIn struct {
	Query string `json:"query" jsonschema:"The VQL to check: one or more statements."`
}

type RunVQLIn struct {
	Query   string            `json:"query" jsonschema:"The VQL to run on the server, like a notebook cell. One or more statements; LET statements carry over to the ones after them."`
	Env     map[string]string `json:"env,omitempty" jsonschema:"Variables to set before the query runs, by name. Omit for none."`
	Columns []string          `json:"columns,omitempty" jsonschema:"Only return these columns. Omit for all columns."`
}

// ----------------------------------------------------------- Outputs

type VQLDiagnostic struct {
	// 1 based, as an editor shows them.
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type ValidateVQLOut struct {
	Valid       bool            `json:"valid"`
	Diagnostics []VQLDiagnostic `json:"diagnostics"`
}

type RunVQLOut struct {
	Results  ResultsOut      `json:"results"`
	Logs     []string        `json:"logs,omitempty"`
	Warnings []VQLDiagnostic `json:"warnings,omitempty"`
	Limits   string          `json:"limits"`
}

// ------------------------------------------------------------- Tools

// validate_vql runs nothing, so it is in the read tier: the LSP
// endpoint only needs READ_RESULTS.
func (self *Server) addVQLReadTools(server *sdk.Server) {
	sdk.AddTool(server, &sdk.Tool{
		Name: "validate_vql",
		Description: "Check VQL without running it: syntax, unknown plugins and functions, and unknown or missing arguments. " +
			"Use it on any VQL you write before running it or putting it in an artifact. Returns each problem with its line and column.",
		Annotations: readOnly("Validate VQL"),
	}, wrap(self, "validate_vql", self.validateVQL))
}

func (self *Server) addQueryTools(server *sdk.Server) {
	sdk.AddTool(server, &sdk.Tool{
		Name: "run_vql",
		Description: "Run VQL on the Velociraptor server, like a notebook cell, and return its rows. " +
			"The query is checked first and not run if it has errors. It runs with this connection's permissions, " +
			"so plugins that need more (for example execve or writing files) fail with a permission error in the logs. " +
			"Results are not stored: if the query returns more rows than fit, narrow it with WHERE, LIMIT or fewer columns.",
		Annotations: changes("Run VQL", true),
	}, wrap(self, "run_vql", self.runVQL))
}

// ---------------------------------------------------- Implementations

// The diagnostic fields the LSP endpoint returns that we use.
type lspDiagnostic struct {
	Range struct {
		Start struct {
			Line      int `json:"line"`
			Character int `json:"character"`
		} `json:"start"`
	} `json:"range"`
	Severity int    `json:"severity"`
	Message  string `json:"message"`
}

func severityName(s int) string {
	switch s {
	case 2:
		return "warning"
	case 3:
		return "info"
	case 4:
		return "hint"
	}
	// 1, or unset: the verifier reports errors.
	return "error"
}

// checkVQL validates a query through the LSP endpoint's stateless
// ValidateOp. ok is false if any diagnostic is an error.
func (self *Server) checkVQL(ctx context.Context, query string) (
	diagnostics []VQLDiagnostic, ok bool, err error) {

	request, err := json.Marshal(map[string]string{"text": query})
	if err != nil {
		return nil, false, err
	}

	resp, err := self.api().LSP(ctx, &api_proto.LSPRequest{
		Operation: lsp_client.ValidateOp,
		Json:      string(request),
	})
	if err != nil {
		return nil, false, err
	}

	var found []lspDiagnostic
	if err := json.Unmarshal([]byte(resp.GetJson()), &found); err != nil {
		return nil, false, fmt.Errorf("reading the validation result: %w", err)
	}

	ok = true
	diagnostics = []VQLDiagnostic{}
	for _, d := range found {
		severity := severityName(d.Severity)
		if severity == "error" {
			ok = false
		}
		diagnostics = append(diagnostics, VQLDiagnostic{
			Line:     d.Range.Start.Line + 1,
			Column:   d.Range.Start.Character + 1,
			Severity: severity,
			Message:  d.Message,
		})
	}
	return diagnostics, ok, nil
}

func (self *Server) validateVQL(ctx context.Context, in ValidateVQLIn) (
	ValidateVQLOut, error) {
	if strings.TrimSpace(in.Query) == "" {
		return ValidateVQLOut{}, errors.New("query is required")
	}

	diagnostics, ok, err := self.checkVQL(ctx, in.Query)
	if err != nil {
		return ValidateVQLOut{}, err
	}
	return ValidateVQLOut{Valid: ok, Diagnostics: diagnostics}, nil
}

// Most log lines we keep, and the longest.
const (
	maxLogLines = 20
	maxLogBytes = 300
)

// The server logs every response part; that is noise for the model.
func isQueryNoise(line string) bool {
	return strings.Contains(line, "Starting query execution") ||
		strings.Contains(line, "Sending response part")
}

func (self *Server) runVQL(ctx context.Context, in RunVQLIn) (RunVQLOut, error) {
	if strings.TrimSpace(in.Query) == "" {
		return RunVQLOut{}, errors.New("query is required")
	}

	diagnostics, ok, err := self.checkVQL(ctx, in.Query)
	if err != nil {
		return RunVQLOut{}, err
	}
	if !ok {
		problems := []string{}
		for _, d := range diagnostics {
			problems = append(problems, fmt.Sprintf("line %d, column %d: %s: %s",
				d.Line, d.Column, d.Severity, d.Message))
		}
		return RunVQLOut{}, fmt.Errorf("the query has errors and was not run:\n%s",
			strings.Join(problems, "\n"))
	}

	names := make([]string, 0, len(in.Env))
	for name := range in.Env {
		names = append(names, name)
	}
	sort.Strings(names)
	var env []*actions_proto.VQLEnv
	for _, name := range names {
		env = append(env, &actions_proto.VQLEnv{Key: name, Value: in.Env[name]})
	}

	// Stop the query on the server as soon as we have enough rows.
	query_ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stream, err := self.api().Query(query_ctx, &actions_proto.VQLCollectorArgs{
		Query: []*actions_proto.VQLRequest{{Name: "mcp", VQL: in.Query}},
		Env:   env,
		// The tool call's own deadline, so the server stops too.
		Timeout:  uint64(self.opts.CallTimeout.Seconds()),
		CpuLimit: self.opts.CollectCPULimit,
	})
	if err != nil {
		return RunVQLOut{}, err
	}

	out := RunVQLOut{
		Results: ResultsOut{Artifact: "VQL", Columns: []string{}, Rows: []map[string]any{}},
		Limits: fmt.Sprintf("max %d rows returned, %d s, %.0f%% CPU",
			self.opts.MaxPageRows, uint64(self.opts.CallTimeout.Seconds()),
			self.opts.CollectCPULimit),
	}
	out.Warnings = append(out.Warnings, diagnostics...)

	seen_columns := map[string]bool{}
	dropped_logs := 0
	more := false

	for {
		resp, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			if more {
				// We cancelled it ourselves.
				break
			}
			return RunVQLOut{}, err
		}

		if line := strings.TrimSpace(resp.GetLog()); line != "" && !isQueryNoise(line) {
			if len(out.Logs) < maxLogLines {
				out.Logs = append(out.Logs, clip(line, maxLogBytes))
			} else {
				dropped_logs++
			}
		}

		if resp.GetResponse() == "" || more {
			continue
		}

		var rows []map[string]any
		if err := json.Unmarshal([]byte(resp.GetResponse()), &rows); err != nil {
			return RunVQLOut{}, fmt.Errorf("reading the query's rows: %w", err)
		}
		for _, c := range resp.GetColumns() {
			if !seen_columns[c] {
				seen_columns[c] = true
				out.Results.Columns = append(out.Results.Columns, c)
			}
		}
		for _, row := range rows {
			if uint64(len(out.Results.Rows)) >= self.opts.MaxPageRows {
				more = true
				cancel()
				break
			}
			out.Results.Rows = append(out.Results.Rows, row)
		}
	}

	if dropped_logs > 0 {
		out.Logs = append(out.Logs, fmt.Sprintf("(%d more log lines not shown)", dropped_logs))
	}

	// There is nothing to page through: the rows are not stored.
	out.Results.TotalRows = int64(len(out.Results.Rows))
	if err := self.fitRows(&out.Results, in.Columns); err != nil {
		return RunVQLOut{}, err
	}

	switch {
	case more:
		out.Results.Truncated = true
		out.Results.Note = fmt.Sprintf("Stopped after %d rows: the query returns more. "+
			"Narrow it with WHERE or LIMIT, or ask for fewer columns.", len(out.Results.Rows))
	case out.Results.Truncated:
		out.Results.Note = fmt.Sprintf("Only %d rows fit in the reply. "+
			"Narrow the query with WHERE or LIMIT, or ask for fewer columns.", len(out.Results.Rows))
	case len(out.Results.Rows) == 0:
		out.Results.Note = "The query returned no rows. Check the logs: a plugin that is not allowed, " +
			"or that failed, reports it there rather than as an error."
	}
	return out, nil
}

// fitRows keeps only the asked for columns and fits the rows under
// the reply cap: it drops rows from the end, and shortens the cells
// of a single huge row.
func (self *Server) fitRows(out *ResultsOut, columns []string) error {
	if len(columns) > 0 && len(out.Columns) > 0 {
		if err := selectColumns(out, columns); err != nil {
			return err
		}
	}

	for len(out.Rows) > 1 && jsonSize(out) > self.opts.MaxReplyBytes {
		out.Rows = out.Rows[:len(out.Rows)*3/4]
		out.Truncated = true
	}

	if len(out.Rows) == 1 && jsonSize(out) > self.opts.MaxReplyBytes {
		for k, v := range out.Rows[0] {
			data, _ := json.Marshal(v)
			if len(data) > 2048 {
				if s, ok := v.(string); ok {
					out.Rows[0][k] = clip(s, 2048)
				} else {
					out.Rows[0][k] = clip(string(data), 2048)
				}
			}
		}
		out.Truncated = true
	}
	return nil
}
