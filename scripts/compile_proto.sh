#!/bin/bash

# Proto 컴파일 스크립트
# 이 스크립트는 proto 파일들을 컴파일하여 Go 코드를 생성합니다.
# 컴파일된 파일들은 각 proto 서브디렉터리에 생성됩니다:
# - proto/web_facade/*.pb.go
# - proto/admin/*.pb.go
# - proto/code_vasp/*.pb.go
# - proto/ethereum/*.pb.go
# - proto/filecoin/*.pb.go

set -e

echo "Proto 컴파일 시작..."

# 필요한 디렉토리 생성
mkdir -p proto/web_facade
mkdir -p proto/code_vasp
mkdir -p proto/admin
mkdir -p proto/filecoin
mkdir -p proto/ethereum

# Google API proto 파일 다운로드 (필요한 경우)
if [ ! -f "proto/google/api/annotations.proto" ]; then
    echo "Google API proto 파일 다운로드 중..."
    mkdir -p proto/google/api
    curl -o proto/google/api/annotations.proto \
        https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/annotations.proto
    curl -o proto/google/api/http.proto \
        https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/http.proto
fi

# Proto 파일 컴파일
echo "Proto 파일 컴파일 중..."

# WebFacade - proto/web_facade 디렉터리에 생성
protoc -I . -I proto \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
    proto/web_facade.proto

# CodeVASP
protoc -I . -I proto \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
    proto/code_vasp.proto

# Admin
protoc -I . -I proto \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
    proto/admin.proto

# Filecoin
protoc -I . -I proto \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
    proto/filecoin.proto

# Ethereum
protoc -I . -I proto \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
    proto/ethereum.proto

echo "Proto 컴파일 완료!"

# 생성된 파일의 패키지명 수정 (go_package 옵션에 패키지명이 지정된 경우)
# proto/admin -> package admin
# proto/code_vasp -> package code_vasp
# proto/ethereum -> package ethereum
# proto/filecoin -> package filecoin
# proto/web_facade -> package web_facade
echo "패키지명 자동 수정 중..."
for dir in admin code_vasp ethereum filecoin web_facade; do
	if [ -d "proto/$dir" ]; then
		for file in proto/$dir/*.pb.go proto/$dir/*.pb.gw.go 2>/dev/null; do
			if [ -f "$file" ]; then
				sed -i "s/^package proto$/package $dir/" "$file"
			fi
		done
	fi
done

# 생성된 파일 확인
echo "생성된 파일들 (proto 디렉터리):"
find proto -name "*.pb.go" -o -name "*.pb.gw.go" | sort

echo "Proto 컴파일 스크립트 실행 완료!"


