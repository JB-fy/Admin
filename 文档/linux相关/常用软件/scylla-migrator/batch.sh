#!/bin/bash
set -uo pipefail

TABLES=(
  表1
  表2
)

CONFIG_DIR="/home/jb/dev/app/pg/p2p/deploy/scylla-migrator"

for TABLE in "${TABLES[@]}"; do
  echo "============================================"
  echo "  开始迁移表: $TABLE"
  echo "  时间: $(date '+%Y-%m-%d %H:%M:%S')"
  echo "============================================"

  TABLE_DIR="$CONFIG_DIR/$TABLE"
  mkdir -p "$TABLE_DIR"

  CONFIG_FILE="$TABLE_DIR/config.yaml"
  SAVEPOINT_DIR="$TABLE_DIR"

  cat > "$CONFIG_FILE" <<EOF
source:
  type: cassandra
  host: 节点IP
  port: 节点端口
  credentials:
    username: 账号
    password: 密码
  # localDC: 多数据中心时才有用，用于选择速度较快的数据中心节点
  keyspace: 键空间
  table: $TABLE
  consistencyLevel: LOCAL_QUORUM
  connections: 8
  preserveTimestamps: true
  fetchSize: 1000
  # splitCount: 256

target:
  type: cassandra
  host: 节点IP
  port: 节点端口
  credentials:
    username: 账号
    password: 密码
  # localDC: 多数据中心时才有用，用于选择速度较快的数据中心节点
  keyspace: 键空间
  table: $TABLE
  consistencyLevel: ONE
  connections: 16
  stripTrailingZerosForDecimals: false

savepoints:
  path: /app/savepoints
  intervalSeconds: 300
EOF

  LATEST_SAVEPOINT=$(ls -t $SAVEPOINT_DIR/savepoint_*.yaml 2>/dev/null | head -1)
  if [ -n "$LATEST_SAVEPOINT" ]; then
    CONFIG_FILE=$LATEST_SAVEPOINT
    sed -i "s|<redacted>|密码|g" "$CONFIG_FILE"
    echo "断点续传: $(basename "$LATEST_SAVEPOINT")"
  fi

  docker run -it --rm --network host -v "$CONFIG_FILE:/app/config.yaml" -v "$SAVEPOINT_DIR:/app/savepoints" scylladb/scylla-migrator:2.1.5 --conf spark.scylla.config=/app/config.yaml

  EXIT_CODE=$?
  if [ $EXIT_CODE -eq 0 ]; then
    echo "  ✅ $TABLE 迁移完成"
  else
    echo "  ❌ $TABLE 迁移失败，退出码: $EXIT_CODE"
    exit $EXIT_CODE
  fi
done

echo "============================================"
echo "  全部表迁移结束: $(date '+%Y-%m-%d %H:%M:%S')"
echo "============================================"