#!/bin/bash
set -uo pipefail

# ===== 配置区 =====
CONFIG_DIR="/home/jb/dev/app/pg/p2p/deploy/scylla-migrator"

TABLES=(
  表1
  表2
)

# ===== 逐表迁移 =====
for TABLE in "${TABLES[@]}"; do
  TABLE_DIR="$CONFIG_DIR/$TABLE"
  mkdir -p "$TABLE_DIR"

  CONFIG_FILE="$TABLE_DIR/config.yaml"
  SAVEPOINT_DIR="$TABLE_DIR"

  echo "============================================"
  echo "  开始迁移表: $TABLE"
  echo "  时间: $(date '+%Y-%m-%d %H:%M:%S')"
  echo "============================================"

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
  consistencyLevel: LOCAL_QUORUM
  connections: 16
  stripTrailingZerosForDecimals: false

savepoints:
  path: /app/savepoints
  intervalSeconds: 300
EOF

  LATEST_SAVEPOINT=$(ls -t $SAVEPOINT_DIR/savepoint_*.yaml 2>/dev/null | head -1)
  if [ -n "$LATEST_SAVEPOINT" ]; then
    echo "  ⚠️  发现已有 savepoint，是否从中断点继续(选择是之前，需先修改文件内密码)？(y/n)"
    read -r resume
    if [ "$resume" = "y" ]; then
      CONFIG_FILE=$LATEST_SAVEPOINT
      echo "  使用 savepoint: $(basename "$LATEST_SAVEPOINT")"
    else
      echo "  重新全量迁移"
    fi
  fi

  docker run -it --rm --network host -v "$CONFIG_FILE:/app/config.yaml" -v "$SAVEPOINT_DIR:/app/savepoints" scylladb/scylla-migrator:2.1.5 --conf spark.scylla.config=/app/config.yaml

  EXIT_CODE=$?
  if [ $EXIT_CODE -eq 0 ]; then
    echo "  ✅ $TABLE 迁移完成"
  else
    echo "  ❌ $TABLE 迁移失败，退出码: $EXIT_CODE"
    echo "  是否继续迁移下一张表？(y/n)"
    read -r confirm
    if [ "$confirm" != "y" ]; then
      echo "用户中断，退出。"
      exit 1
    fi
  fi
  echo ""
done

echo "============================================"
echo "  全部表迁移结束: $(date '+%Y-%m-%d %H:%M:%S')"
echo "============================================"