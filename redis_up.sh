#!/bin/bash

# Check if redis container is already running
if [ $(docker ps -q -f name=todo_redis) ]; then
    echo "Redis container is already running."
elif [ $(docker ps -aq -f name=todo_redis) ]; then
    echo "Starting existing Redis container..."
    docker start todo_redis
else
    echo "Creating and starting new Redis container..."
    docker run --name todo_redis -p 6379:6379 -d redis:latest
fi

echo "Redis is up and running on port 6379."
