#!/usr/bin/env bash
# MR AI 代码审查（GitHub Actions 版，借鉴 appleads-saas aireview）
#
# 环境变量：
#   必填：AI_API_KEY、GITHUB_TOKEN、PR_NUMBER、BASE_SHA
#   可选：AI_API_URL / AI_MODEL / AI_REVIEW_PROMPT_FILE / AI_REVIEW_SCOPE /
#         AI_REVIEW_FILE_PATTERN / AI_REVIEW_EXCLUDE_PATTERN / AI_REVIEW_BATCH_BYTES
#
# 行为：按文件模式筛选 PR 变更 → 逐批送 LLM → 汇总为一条 PR 评论
#       （先删除本脚本的历史评论，避免刷屏）。审查失败不阻断合并（job continue-on-error）。
set -Eeuo pipefail

REPO_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$REPO_DIR"

PROMPT_FILE="aireview/prompts/${AI_REVIEW_PROMPT_FILE:-review_system.md}"
SCOPE="${AI_REVIEW_SCOPE:-代码}"
FILE_PATTERN="${AI_REVIEW_FILE_PATTERN:-\.go$}"
EXCLUDE_PATTERN="${AI_REVIEW_EXCLUDE_PATTERN:-(^|/)(vendor|node_modules|dist)/}"
BATCH_BYTES="${AI_REVIEW_BATCH_BYTES:-180000}"
AI_API_URL="${AI_API_URL:-https://ark.cn-beijing.volces.com/api/v3/chat/completions}"
AI_MODEL="${AI_MODEL:-deepseek-v4-pro-260425}"
COMMENT_MARKER="<!-- ai-review: ${AI_REVIEW_PROMPT_FILE:-default} -->"

# ---------------------------------------------------------------- 前置检查
for var in AI_API_KEY GITHUB_TOKEN PR_NUMBER BASE_SHA; do
  if [ -z "${!var:-}" ]; then
    echo "缺少必需变量 ${var}，跳过 AI 审查"
    exit 0
  fi
done
command -v jq >/dev/null || { echo "缺少 jq"; exit 0; }
[ -f "$PROMPT_FILE" ] || { echo "提示词文件不存在: $PROMPT_FILE"; exit 0; }

SYSTEM_PROMPT=$(cat "$PROMPT_FILE")

# ---------------------------------------------------------------- 变更文件筛选
# 兼容 bash 3.2（macOS 自带），不使用 mapfile
FILES=()
while IFS= read -r f; do
  [ -n "$f" ] && FILES+=("$f")
done < <(
  git diff --name-only "${BASE_SHA}...HEAD" \
    | grep -E "$FILE_PATTERN" \
    | grep -Ev "$EXCLUDE_PATTERN" || true
)
if [ "${#FILES[@]}" -eq 0 ]; then
  echo "范围(${SCOPE})内无变更文件，跳过 AI 审查"
  exit 0
fi
echo "审查 ${#FILES[@]} 个文件（${SCOPE}）"

# ---------------------------------------------------------------- 组装分批 diff
TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT

batch_num=0
total=0
new_batch() {
  batch_num=$(( batch_num + 1 ))
  batch_file="$TMP_DIR/batch_$(printf '%03d' "$batch_num").txt"
  : > "$batch_file"
  total=0
}
new_batch

for f in "${FILES[@]}"; do
  diff_text=$(git diff "${BASE_SHA}...HEAD" -- "$f" || true)
  [ -n "$diff_text" ] || continue
  chunk=$'\n\n### FILE: '"$f"$'\n'"$diff_text"
  size=${#chunk}
  if [ $(( total + size )) -gt "$BATCH_BYTES" ] && [ -s "$batch_file" ]; then
    new_batch
  fi
  printf '%s' "$chunk" >> "$batch_file"
  total=$(( total + size ))
done

BATCHES=$(ls "$TMP_DIR"/batch_*.txt 2>/dev/null | wc -l | tr -d '[:space:]')
if [ "${BATCHES:-0}" -eq 0 ]; then
  echo "筛选后无有效 diff，跳过"
  exit 0
fi
echo "共 $BATCHES 批次送审"

# ---------------------------------------------------------------- 调用 LLM
call_llm() {
  local user_content="$1"
  local payload response
  payload=$(jq -n \
    --arg model "$AI_MODEL" \
    --arg sys "$SYSTEM_PROMPT" \
    --arg user "$user_content" \
    '{model: $model, temperature: 0.2,
      messages: [{role: "system", content: $sys}, {role: "user", content: $user}]}')

  local attempt=1
  while [ "$attempt" -le 3 ]; do
    response=$(curl -sS --max-time 600 -X POST "$AI_API_URL" \
      -H "Content-Type: application/json" \
      -H "Authorization: Bearer $AI_API_KEY" -d "$payload" || true)
    local content
    content=$(printf '%s' "$response" | jq -r '.choices[0].message.content // empty' 2>/dev/null || true)
    if [ -n "$content" ]; then
      printf '%s' "$content"
      return 0
    fi
    echo "第 $attempt 次调用失败，重试..."
    attempt=$(( attempt + 1 ))
    sleep 5
  done
  return 1
}

RESULTS=""
n=0
for b in "$TMP_DIR"/batch_*.txt; do
  n=$(( n + 1 ))
  echo "送审批次 $n/$BATCHES ..."
  user_content="以下是第 ${n}/${BATCHES} 批次变更 diff。只审查本批次内容：$(cat "$b")"
  out=$(call_llm "$user_content") || out="（本批次审查失败，见流水线日志）"
  RESULTS+=$'\n\n---\n\n'"批次 ${n}/${BATCHES}"$'\n\n'"$out"
done

# ---------------------------------------------------------------- 发布 PR 评论
BODY="${COMMENT_MARKER}

## 🤖 AI 代码审查（${SCOPE}）
${RESULTS}

---
评分与分级仅为建议；P0 建议合并前修复。本评论由 \`.github/workflows/ai-review.yml\` 生成，非人工评审，不能替代 make ci 与三审查 skill。"

api() { curl -sS -H "Authorization: Bearer $GITHUB_TOKEN" "$@"; }

# 删除历史评论（带同 marker），避免每次 PR 刷屏
existing_ids=$(api "https://api.github.com/repos/${GITHUB_REPOSITORY}/issues/${PR_NUMBER}/comments?per_page=100" 2>/dev/null \
  | jq -r 'if type == "array" then (.[] | select(.body | startswith("'"${COMMENT_MARKER}"'")) | (.id | tostring)) else empty end' || true) || true
while IFS= read -r cid; do
  [ -n "$cid" ] || continue
  api -X DELETE "https://api.github.com/repos/${GITHUB_REPOSITORY}/issues/comments/${cid}" >/dev/null 2>&1 || true
done <<EOF2
${existing_ids}
EOF2

payload=$(jq -n --arg body "$BODY" '{body: $body}')
resp=$(api -X POST -H "Content-Type: application/json" \
  -d "$payload" \
  "https://api.github.com/repos/${GITHUB_REPOSITORY}/issues/${PR_NUMBER}/comments")
comment_id=$(printf '%s' "$resp" | jq -r '.id // empty' 2>/dev/null || true)
if [ -n "$comment_id" ]; then
  echo "AI 审查评论已发布: ${comment_id}"
else
  echo "评论发布失败：$(printf '%s' "$resp" | head -c 300)"
  exit 1
fi
