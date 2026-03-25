@echo off
REM =============================================
REM Windows batch script to generate Go gRPC and gRPC-Gateway code
REM =============================================

REM ======= Configure paths =======
REM Path to protoc executable
set PROTOC_PATH=C:\protoc-34.1-win64\bin\protoc.exe

REM Path to Google API protos (download from https://github.com/googleapis/googleapis)
set GOOGLEAPIS_PATH=C:\googleapis

REM Output directory for generated Go files
set OUT_DIR=internal\pb

REM Create output directory if it doesn't exist
if not exist %OUT_DIR% mkdir %OUT_DIR%

REM ======= Check protoc exists =======
if not exist %PROTOC_PATH% (
    echo ERROR: protoc.exe not found at %PROTOC_PATH%
    pause
    exit /b 1
)

REM ======= Generate Order Service gRPC code =======
echo Generating Order Service gRPC code...
%PROTOC_PATH% -I proto\ -I %GOOGLEAPIS_PATH% proto\order.proto ^
    --go_out=%OUT_DIR% --go_opt=paths=source_relative ^
    --go-grpc_out=%OUT_DIR% --go-grpc_opt=paths=source_relative

REM ======= Generate Inventory Service gRPC code =======
echo Generating Inventory Service gRPC code...
%PROTOC_PATH% -I proto\ proto\inventory.proto ^
    --go_out=%OUT_DIR% --go_opt=paths=source_relative ^
    --go-grpc_out=%OUT_DIR% --go-grpc_opt=paths=source_relative

REM ======= Generate Order Service gRPC-Gateway code =======
echo Generating Order Service gRPC-Gateway code...
%PROTOC_PATH% -I proto\ -I %GOOGLEAPIS_PATH% proto\order.proto ^
    --grpc-gateway_out=%OUT_DIR% --grpc-gateway_opt=paths=source_relative

REM ======= Generate Inventory Service gRPC-Gateway code =======
echo Generating Inventory Service gRPC-Gateway code...
%PROTOC_PATH% -I proto\ proto\inventory.proto ^
    --grpc-gateway_out=%OUT_DIR% --grpc-gateway_opt=paths=source_relative

echo =============================================
echo All proto files have been successfully generated in %OUT_DIR%
pause
