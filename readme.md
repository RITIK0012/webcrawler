* Concurrent Web Crawler with MySQL Integration

** OVERVIEW

This project is a concurrent web crawler built using Go (Golang).  
It efficiently crawls web pages concurrently using goroutines and channels, extracts links and metadata, and stores the data into a MySQL database.  
The system supports rate limiting, context cancellation, and depth-based crawling to prevent infinite loops or server overloads.


** FEATURES

- Crawl web pages concurrently using worker pools  
- Limit crawling depth using maxDepth  
- Prevent server overload with rate limiting (time.Ticker)  
- Store crawled results in MySQL database  
- Avoid duplicate URLs using a visited set  
- Modular design with clean folder structure  


