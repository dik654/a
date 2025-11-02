#!/bin/bash

# CodeVASP Docker 컨테이너 실행 스크립트
# 사용법: ./scripts/docker_codevasp.sh [start|stop|restart|logs|status]

IMAGE_NAME="aej6xvrqt6.execute-api.ap-northeast-2.amazonaws.com/code-cipher:latest"
CONTAINER_NAME="code-cipher"
PORT="8787"

# 환경변수
CODE_ALLIANCE_PRIVATE_KEY="${CODE_ALLIANCE_PRIVATE_KEY:-U4hnexp4n7F+Af64bFXCI0twUd7z41po4CqWwz+Tqqw=}"
BUILD_TIME="${BUILD_TIME:-2025-04-30T12:44:30Z}"
IMAGE_TAG="${IMAGE_TAG:-0dd386e}"

# 컨테이너 시작
start() {
    echo "=== CodeVASP Docker 컨테이너 시작 ==="
    
    # 이미지 pull
    echo "이미지 Pull 중..."
    docker pull "$IMAGE_NAME"
    
    if [ $? -ne 0 ]; then
        echo "❌ 이미지 Pull 실패!"
        echo "이미지 레지스트리에 접근 권한이 필요할 수 있습니다."
        echo "AWS ECR 로그인 필요:"
        echo "  aws ecr get-login-password --region ap-northeast-2 | docker login --username AWS --password-stdin aej6xvrqt6.execute-api.ap-northeast-2.amazonaws.com"
        exit 1
    fi
    
    # 기존 컨테이너가 있으면 제거
    if [ "$(docker ps -aq -f name=$CONTAINER_NAME)" ]; then
        echo "기존 컨테이너 제거 중..."
        docker rm -f "$CONTAINER_NAME"
    fi
    
    # 컨테이너 실행
    echo "컨테이너 실행 중..."
    docker run -d \
        --name "$CONTAINER_NAME" \
        -p "$PORT:8787" \
        -e PORT=8787 \
        -e CODE_ALLIANCE_PRIVATE_KEY="$CODE_ALLIANCE_PRIVATE_KEY" \
        -e BUILD_TIME="$BUILD_TIME" \
        -e IMAGE_TAG="$IMAGE_TAG" \
        --restart unless-stopped \
        --log-driver json-file \
        --log-opt max-size=10m \
        --log-opt max-file=3 \
        "$IMAGE_NAME"
    
    if [ $? -eq 0 ]; then
        echo "✅ 컨테이너 시작 완료!"
        echo ""
        echo "컨테이너 상태 확인:"
        docker ps -f name="$CONTAINER_NAME"
        echo ""
        echo "로그 확인: ./scripts/docker_codevasp.sh logs"
    else
        echo "❌ 컨테이너 시작 실패!"
        exit 1
    fi
}

# 컨테이너 중지
stop() {
    echo "=== CodeVASP Docker 컨테이너 중지 ==="
    if [ "$(docker ps -aq -f name=$CONTAINER_NAME)" ]; then
        docker stop "$CONTAINER_NAME"
        echo "✅ 컨테이너 중지 완료"
    else
        echo "⚠️ 실행 중인 컨테이너가 없습니다"
    fi
}

# 컨테이너 재시작
restart() {
    echo "=== CodeVASP Docker 컨테이너 재시작 ==="
    stop
    sleep 2
    start
}

# 로그 확인
logs() {
    echo "=== CodeVASP Docker 컨테이너 로그 ==="
    if [ "$(docker ps -aq -f name=$CONTAINER_NAME)" ]; then
        docker logs -f --tail 100 "$CONTAINER_NAME"
    else
        echo "⚠️ 컨테이너가 존재하지 않습니다"
    fi
}

# 컨테이너 상태 확인
status() {
    echo "=== CodeVASP Docker 컨테이너 상태 ==="
    if [ "$(docker ps -aq -f name=$CONTAINER_NAME)" ]; then
        docker ps -a -f name="$CONTAINER_NAME"
        echo ""
        echo "상세 정보:"
        docker inspect "$CONTAINER_NAME" | grep -A 10 "State"
    else
        echo "⚠️ 컨테이너가 존재하지 않습니다"
    fi
}

# 컨테이너 내부 접속
exec_shell() {
    echo "=== CodeVASP Docker 컨테이너 내부 접속 ==="
    if [ "$(docker ps -q -f name=$CONTAINER_NAME)" ]; then
        docker exec -it "$CONTAINER_NAME" /bin/bash
    else
        echo "⚠️ 실행 중인 컨테이너가 없습니다"
    fi
}

# 사용법 출력
usage() {
    echo "사용법: $0 [start|stop|restart|logs|status|shell]"
    echo ""
    echo "명령어:"
    echo "  start   - 컨테이너 시작"
    echo "  stop    - 컨테이너 중지"
    echo "  restart - 컨테이너 재시작"
    echo "  logs    - 컨테이너 로그 확인"
    echo "  status  - 컨테이너 상태 확인"
    echo "  shell   - 컨테이너 내부 접속"
    echo ""
    echo "환경변수:"
    echo "  CODE_ALLIANCE_PRIVATE_KEY - Code Alliance Private Key (기본값: 제공된 값)"
    echo "  BUILD_TIME               - 빌드 시간 (기본값: 2025-04-30T12:44:30Z)"
    echo "  IMAGE_TAG                - 이미지 태그 (기본값: 0dd386e)"
}

# 메인 로직
case "${1:-}" in
    start)
        start
        ;;
    stop)
        stop
        ;;
    restart)
        restart
        ;;
    logs)
        logs
        ;;
    status)
        status
        ;;
    shell)
        exec_shell
        ;;
    *)
        usage
        exit 1
        ;;
esac

