package imagesearch

import (
	"context"
	"sync"
)

// LinkCandidates resolves candidates concurrently and preserves provider order and partial errors.
func LinkCandidates(ctx context.Context, resolver MovieResolver, response Response, opts LinkOptions) (LinkResult, error) {
	result := LinkResult{Response: response}
	matches := make([]Match, len(response.Candidates))
	if len(response.Candidates) == 0 {
		return result, nil
	}
	var wait sync.WaitGroup
	wait.Add(len(response.Candidates))
	for index, candidate := range response.Candidates {
		go func(index int, candidate Candidate) {
			defer wait.Done()
			match := Match{Candidate: candidate}
			movieID, err := resolver.ResolveMovieNumberExact(ctx, candidate.Number)
			if err != nil {
				match.Error = &LinkError{Stage: "link", Code: "resolve", Message: err.Error(), cause: err}
				matches[index] = match
				return
			}
			match.MovieID = movieID
			if opts.SkipMovieDetail {
				matches[index] = match
				return
			}
			movie, err := resolver.GetMovie(ctx, movieID)
			match.Movie = movie
			if err != nil {
				match.Error = &LinkError{Stage: "link", Code: "detail", Message: err.Error(), cause: err}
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
