> # Go Sorting Server with Docker --

This project involves the development of a Go server that exposes two endpoints (`/process-single` and `/process-concurrent`). The server is designed to sort arrays provided in the request and return the time taken to execute the sorting in both sequential and concurrent manners. The implementation includes the following components: 

 

## Server Setup: 

The Go server listens on port 8000. 

Two endpoints are implemented: `/process-single` for sequential processing and `/process-concurrent `for concurrent processing. 

 

## Input Format: 

The server accepts a JSON file named payload.json with the structure: 

	{ 

    		"to_sort": [[3, 2, 1], [6, 5, 4], [9, 8, 7]] 

	} 

  Each element in the `to_sort` array is a sub-array that needs to be sorted. 



## Task Implementation: 

For the `/process-single` endpoint, arrays are sorted sequentially. 

For the `/process-concurrent `endpoint, arrays are sorted concurrently using Go's concurrency features. 

 

## Response Format: 

Both endpoints return a JSON response with the structure: 

	resp := SortResponse{ 

        		SortedArrays: sortedArrays, 

       		TimeNS:       timeTaken.Nanoseconds(), 

    	} 

 

## Performance Measurement: 

The time taken to sort all sub-arrays in each endpoint is measured in nanoseconds using Go's time package. 

 

## Dockerization: 

The Go server is containerized using Docker. 

A Dockerfile is provided for building the Docker image. 

 

## Submission: 

The Docker image is pushed to Docker Hub. 

The source code repository link and the Docker Hub link are submitted for evaluation. 

##  Access:

###### curl for '/process-single' endpoint:
	curl -X POST -H "Content-Type: application/json" -d @payload.json http://localhost:8000/process-single

###### curl for '/process-concurrent' endpoint:
	curl -X POST -H "Content-Type: application/json" -d @payload.json http://localhost:8000/process-concurrent

##  Input and Output:
###### Input:
	{
    "to_sort": [[3, 2, 1], [6, 5, 4], [9, 8, 7]]
	}

###### output:
- process-single:
		{"sorted_arrays":[[1,2,3],[4,5,6],[7,8,9]],"time_ns":1800}
- /process-concurrent:
		{"sorted_arrays":[[7,8,9],[1,2,3],[4,5,6]],"time_ns":64300}
