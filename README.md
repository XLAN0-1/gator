gator 

Requirements:
- Postgres
- golang
- sqlc 
- goose (migrations)


Config file required at ~/.gatorconfig.json with object like
{
    "db_url": DB_URL,
    "current_user_name": CURRENT_USER
}

Test by using go run . [command] [args]