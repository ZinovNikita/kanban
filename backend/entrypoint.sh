set -e

if [ ! -f go.mod ]; then
  echo "go.mod не найден — инициализируем модуль"
  go mod init backend
fi

go mod tidy

exec go run .
