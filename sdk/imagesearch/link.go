package imagesearch

import (
	"context"
	"sync"
)

// LinkCandidates resolves candidates concurrently and preserves provider order and partial errors.
func LinkCandidates(ctx context.Context, resolver MovieResolver, response ReverseSearchResponse, opts ImageSearchOptions) (ImageSearchResult, error) {
	result := ImageSearchResult{ReverseSearch: response}
	matches := make([]ImageSearchMatch, len(response.Candidates))
	if len(response.Candidates) == 0 {
		return result, nil
	}
	var wait sync.WaitGroup
	wait.Add(len(response.Candidates))
	for index, candidate := range response.Candidates {
		go func(index int, candidate ReverseSearchCandidate) {
			defer wait.Done()
			match := ImageSearchMatch{Candidate: candidate}
			movieID, err := resolver.ResolveNumberExact(ctx, candidate.VideoCode)
			if err != nil {
				match.Error = &ImageSearchError{Stage: "link", Code: "resolve", Message: err.Error(), cause: err}
				matches[index] = match
				return
			}
			match.MovieID = movieID
			if opts.SkipMovieDetail {
				matches[index] = match
				return
			}
			movie, err := resolver.Get(ctx, movieID)
			match.Movie = movie
			if err != nil {
				match.Error = &ImageSearchError{Stage: "link", Code: "detail", Message: err.Error(), cause: err}
				matches[index] = match
				return
			}
			matches[index] = match
		}(index, candidate)
	}
	wait.Wait()
	result.Matches = matches
	return result, nil
}
