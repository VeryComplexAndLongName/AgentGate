package repository

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

func (f *forgeClient) labWrite(q ForgeRequest) ForgeResult {
	a := q.Args
	method, path, data := "POST", labPath(a), fields{}
	sha := strings.Fields(q.Expected)[1]
	switch q.Tool {
	case "workspace_branch":
		path = "/repository/branches"
		if a.Action == "delete" {
			method = "DELETE"
			path += "/" + url.PathEscape(a.Branch)
			data = nil
		} else {
			data = fields{"branch": a.Branch, "ref": sha}
		}
	case "workspace_pr":
		switch a.Action {
		case "create":
			path = "/merge_requests"
			data = fields{"source_branch": a.Branch, "target_branch": a.Base, "title": a.Title, "description": a.Body, "remove_source_branch": false}
		case "update":
			method = "PUT"
			if a.Title != "" {
				data["title"] = a.Title
			}
			if a.Body != "" {
				data["description"] = a.Body
			}
		case "close":
			method = "PUT"
			data["state_event"] = "close"
		}
	case "workspace_review":
		switch a.Action {
		case "approve":
			path += "/approve"
			data["sha"] = sha
		case "request_changes":
			return f.labRequestChanges(a)
		case "review":
			path += "/discussions"
			data["body"] = a.Body
		case "comment":
			path += "/notes"
			data["body"] = a.Body
		}
	case "workspace_ci":
		// GitLab retry only reschedules failed or canceled jobs. For a green
		// pipeline create a fresh pipeline on its original, still matching ref.
		var run labPipeline
		if e := f.get(labRun(a), &run); e != nil {
			return refused(e.Error())
		}
		if run.ID != a.Run || fmt.Sprintf("pipeline %d %s %s", a.Run, run.Status, run.SHA) != q.Expected {
			return refused("Pipeline changed. Check again.")
		}
		switch run.Status {
		case "failed", "canceled":
			path = labRun(a) + "/retry"
		case "success":
			b, e := f.labBranch(run.Ref)
			if e != nil || b.Commit.ID != run.SHA {
				return refused("Pipeline ref is unavailable or has moved.")
			}
			path = "/pipeline"
			data["ref"] = run.Ref
		default:
			return refused("Only completed successful, failed or canceled pipelines can be rerun.")
		}
	case "workspace_merge":
		method = "PUT"
		path += "/merge"
		data = fields{"sha": sha, "should_remove_source_branch": false}
	default:
		return refused("Unsupported GitLab action.")
	}
	b, e := f.request(method, path, data)
	if e != nil {
		return refused(e.Error())
	}
	if q.Tool == "workspace_merge" {
		var mr labMR
		if json.Unmarshal(b, &mr) != nil || mr.IID != a.Number || mr.State != "merged" {
			mr, e = f.labMR(a)
			if e != nil || mr.State != "merged" || mr.SHA != sha {
				return unverifiedMerge(a.Number)
			}
		}
		commit := mr.MergeSHA
		if commit == "" {
			commit = mr.SquashSHA
		}
		if commit == "" {
			commit = mr.SHA
		}
		return output(fields{"accepted": "merge", "number": a.Number, "merged": true, "sha": commit, "web_url": mr.URL}, nil)
	}
	var result struct {
		Number int64           `json:"iid,omitempty"`
		ID     json.RawMessage `json:"id,omitempty"`
		State  string          `json:"state,omitempty"`
		Status string          `json:"status,omitempty"`
		URL    string          `json:"web_url,omitempty"`
	}
	if len(b) > 0 {
		_ = json.Unmarshal(b, &result)
	}
	if q.Tool == "workspace_review" && a.Action == "approve" && a.Body != "" {
		if _, e = f.request("POST", labPath(a)+"/notes", fields{"body": a.Body}); e != nil {
			return refused("Approval submitted, note failed. Inspect the MR before any further action.")
		}
	}
	return output(fields{"accepted": a.Action, "result": result}, nil)
}

// The REST approval endpoint has no change-request action. Only this fixed
// mutation is allowed. All caller inputs are GraphQL variables.
func (f *forgeClient) labRequestChanges(a ForgeArgs) ForgeResult {
	graph := *f
	graph.root = GitLab + "/api/graphql"
	const mutation = `mutation RequestChanges($path:ID!,$iid:String!){mergeRequestRequestChanges(input:{projectPath:$path,iid:$iid}){errors mergeRequest{iid}}}`
	iid := strconv.FormatInt(a.Number, 10)
	b, e := graph.request("POST", "", fields{"query": mutation, "variables": fields{"path": f.project, "iid": iid}})
	if e != nil {
		return refused(e.Error())
	}
	var reply struct {
		Errors []json.RawMessage
		Data   struct {
			MergeRequestRequestChanges struct {
				Errors       []string
				MergeRequest struct{ IID string }
			}
		}
	}
	if json.Unmarshal(b, &reply) != nil || len(reply.Errors) > 0 || len(reply.Data.MergeRequestRequestChanges.Errors) > 0 || reply.Data.MergeRequestRequestChanges.MergeRequest.IID != iid {
		return refused("GitLab did not confirm the change request. Check reviewer eligibility, licensing and current MR state.")
	}
	if _, e = f.request("POST", labPath(a)+"/notes", fields{"body": a.Body}); e != nil {
		return refused("Changes requested, note failed. Inspect the MR before any further action.")
	}
	return output(fields{"accepted": "request_changes", "iid": a.Number}, nil)
}
