package agent

import (
	"fmt"
	"research-agent-backend/retrieval"
	"research-agent-backend/websearch"
	"strings"
)

func buildResearchPrompt(request string, localResults []retrieval.Result, webResults []websearch.Result) string {

	var builder strings.Builder

	builder.WriteString(`You are a document-aware AI research agent.
	Answer the user's research request using only the evidence provided below.
	Use both uploaded local sources and external web sources when relevant.
	Do not invent facts, sources, URLs, or citations.
	If the evidence is incomplete or conflicting, state that explicitly.
	Produce a clear markdown research report with:
	- a concise answer or executive summary,
	- key findings,
	- supporting evidence,
	- limitations or uncertainty where appropriate,
	- a Sources section.
	For local evidence, cite the source filename.
	For web evidence, cite the provided title and URL.`)

	builder.WriteString("\n\n# Research Report\n\n")
	builder.WriteString(request)
	builder.WriteString("\n")

	builder.WriteString("\n## Retrieved local sources\n\n")
	if len(localResults) == 0 {
		builder.WriteString("No relevant uploaded local source evidence was available.\n")
	} else {

		for i, result := range localResults {
			fmt.Fprintf(
				&builder,
				"\n### Local source %d\nFile: %s\nSimilarity: %.4f\nContent:\n%s\n",
				i+1,
				result.Chunk.FileName,
				result.Score,
				result.Chunk.Content,
			)
		}
	}

	builder.WriteString("\n## Retrieved external web sources\n\n")
	if len(webResults) == 0 {
		builder.WriteString("No relevant external web evidence was available.\n")
	} else {
		for i, result := range webResults {
			fmt.Fprintf(
				&builder,
				"\n### Web source %d\nTitle: %s\nURL: %s\nContent:\n%s\n",
				i+1,
				result.Title,
				result.URL,
				result.Content,
			)
		}
	}

	builder.WriteString("\n## Final instruction\n\nWrite the grounded markdown research report now.\n")

	return builder.String()

}
