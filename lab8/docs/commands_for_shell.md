# non-official, only for dev's usage
# contains commands, I could use while showing
---
# new_user, file could be swapped
curl.exe -X POST http://localhost:8080/users -H "Content-Type: application/json" --data-binary "@users/user1.json"
# show users with pagination, limit could be swapped
curl.exe "http://localhost:8080/users?page=1&limit=10"
# get by {id}
curl.exe http://localhost:8080/users/1
# change by {id}, shell troubles, so only with file
curl.exe -X PUT http://localhost:8080/users/1 -H "Content-Type: application/json" --data-binary "@users/user3.json"
# delete by id, -i to see exit code
curl.exe -X DELETE http://localhost:8080/users/1 -i
# filter, by age (also could be swapped)
curl.exe "http://localhost:8080/users?&min_age=50&max_age=40"  
# check health 
 curl.exe "http://localhost:8080/health"
# show test, tags before ./...
# -v (detailed)
# -run {TestName} (specific test)
go test ./...