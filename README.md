# RabbitMQ Cluster Setup

A production-ready 3-node RabbitMQ cluster using Docker Compose.

## Quick Start

### Setup

```bash
# Copy environment file
cp .env.example .env
```

### Start the cluster

```bash
docker-compose up -d
```

### Check cluster status

```bash
docker-compose exec rabbitmq-1 rabbitmq-diagnostics cluster_status
```

### View logs

```bash
docker-compose logs -f rabbitmq-1
```

### Stop the cluster

```bash
docker-compose down
```

## Access

- **Management UI**: <http://localhost:15672>
- **AMQP Nodes**:
  - Node 1: `amqp://guest:guest@localhost:5672`
  - Node 2: `amqp://guest:guest@localhost:5673`
  - Node 3: `amqp://guest:guest@localhost:5674`

Default credentials: `guest` / `guest`

## Configuration

Edit `.env` to customize:

- `RABBITMQ_VERSION`: RabbitMQ version
- `RABBITMQ_USER`: Admin username
- `RABBITMQ_PASSWORD`: Admin password
- `RABBITMQ_ERLANG_COOKIE`: Secret for node communication (must match across cluster)

Edit `rabbitmq.conf` for advanced RabbitMQ settings.

## Architecture

- **3 independent nodes** automatically clustered
- **Persistent volumes** for data durability
- **Health checks** on all nodes
- **Bridge network** for secure inter-node communication
- **Management UI enabled** on each node (for redundancy)

## Common Commands

### Add a new admin user

```bash
docker-compose exec rabbitmq-1 rabbitmqctl add_user myuser mypassword
docker-compose exec rabbitmq-1 rabbitmqctl set_permissions -p / myuser ".*" ".*" ".*"
docker-compose exec rabbitmq-1 rabbitmqctl set_user_tags myuser administrator
```

### Check node connectivity

```bash
docker-compose exec rabbitmq-1 rabbitmq-diagnostics resolved_peers
```

### Reset a node (caution: data loss)

```bash
docker-compose exec rabbitmq-1 rabbitmqctl reset
docker-compose exec rabbitmq-1 rabbitmqctl start_app
```

## Next Steps

1. Change default credentials in `.env`
2. Update `RABBITMQ_ERLANG_COOKIE` for security
3. Customize `rabbitmq.conf` based on your workload
4. Set up persistent volume backups
5. Configure firewall rules for production

## Troubleshooting

### Nodes not clustering

- Check `RABBITMQ_ERLANG_COOKIE` is identical across all nodes
- Verify network connectivity: `docker-compose exec rabbitmq-1 ping rabbitmq-2`
- Check logs: `docker-compose logs rabbitmq-1`

### Out of disk space

- Increase container storage or adjust `disk_free_limit` in `rabbitmq.conf`

### High memory usage

- Adjust `vm_memory_high_watermark.relative` in `rabbitmq.conf`
