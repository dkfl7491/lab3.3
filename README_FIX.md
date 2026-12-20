# Исправления по замечаниям преподавателя (ЛР №3, вариант 6)

1. C++: общие тесты в cpp/framework_cases.h и три точки входа:
   tests.cpp (Boost.Test), gtest_tests.cpp, catch_tests.cpp.
   Во всех трёх добавлен сценарий file_serialization.
2. C++: FileIO.h — saveObjectFile/loadObjectFile; настоящие бинарные файлы,
   в том числе для OpenTable<int> и OpenTable<string>. При загрузке передаётся
   новый пустой объект; для OpenTable — с требуемым режимом пробирования.
3. Go: в singlylist.go и doublylist.go добавлены операции из ЛР1
   InsertBefore, InsertAfter, RemoveFront, RemoveBack, RemoveValue,
   RemoveBefore, RemoveAfter, Contains, Get. Len и Values сохраняются.
   При повторяющихся значениях используется первое вхождение target.
4. Go: fileio.go — файловая сериализация JSON и Gob; для открытых таблиц
   сохраняются также настройки. Тесты fileio_test.go и list_operations_test.go,
   плюс Testify в testify_test.go.

## Повторная проверка в Ubuntu

Из корневого каталога (где Makefile, cpp, go):
```bash
make -C cpp coverage > boost-results.txt 2>&1
tail -n 14 boost-results.txt
make -C cpp coverage-gtest > gtest-results.txt 2>&1
tail -n 14 gtest-results.txt
make -C cpp coverage-catch2 > catch2-results.txt 2>&1
tail -n 14 catch2-results.txt
make go-coverage | tee go-results.txt
make coverage-modes > modes-results.txt 2>&1
tail -n 25 modes-results.txt
make lint
make sanitize
```

Контрольный пример записи на диск (файлы создаются в текущем каталоге):
```bash
make -C cpp file-demo
./cpp/file-demo
xxd demo-cpp.bin
(cd go && go run ./cmd/filedemo && cat demo-go.json && xxd demo-go.bin)
```

Старые результаты покрытия относятся к предыдущей редакции. Перегенерируйте
HTML-отчёты и не используйте старые проценты как результаты новых тестов.
