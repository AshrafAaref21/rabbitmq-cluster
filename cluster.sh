#!/bin/bash
# RabbitMQ Cluster Helper Script

set -e

case "${1:-help}" in
  start)
    echo "Starting RabbitMQ cluster..."
    docker-compose up -d
    echo "Waiting for nodes to be healthy..."
    sleep 5
    docker-compose exec -T rabbitmq-1 rabbitmq-diagnostics cluster_status
    ;;
  stop)
    echo "Stopping RabbitMQ cluster..."
    docker-compose down
    ;;
  status)
    docker-compose exec rabbitmq-1 rabbitmq-diagnostics cluster_status
    ;;
  logs)
    docker-compose logs -f "${2:-rabbitmq-1}"
    ;;
  reset)
    echo "WARNING: This will reset the cluster and lose all data!"
    read -p "Continue? (yes/no) " -n 3 -r
    echo
    if [[ $REPLY =~ ^yes$ ]]; then
      docker-compose down -v
      echo "Cluster reset. Run 'docker-compose up -d' to restart."
    fi
    ;;
  *)
    echo "RabbitMQ Cluster Helper"
    echo ""
    echo "Usage: $0 {start|stop|status|logs|reset}"
    echo ""
    echo "  start   - Start the cluster"
    echo "  stop    - Stop the cluster"
    echo "  status  - Show cluster status"
    echo "  logs    - View logs (optionally: $0 logs rabbitmq-2)"
    echo "  reset   - Destroy cluster and volumes (data loss)"
    ;;
esac
