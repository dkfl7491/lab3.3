CXX=g++
FLAGS=-std=c++17 -Wall -Wextra -Wpedantic -O0 -g
SRC=Serialization.cpp Array.cpp ForwardList.cpp List.cpp Queue.cpp Stack.cpp FullBinaryTree.cpp
.PHONY: test coverage lint clean
tests: tests.cpp $(SRC) $(wildcard *.h)
	$(CXX) $(FLAGS) --coverage tests.cpp $(SRC) -o $@
test: tests
	./tests
coverage: tests
	rm -f tests-*.gcda *.gcov
	./tests
	gcov -b tests-*.gcno
	python3 coverage.py
lint:
	clang-tidy $(SRC) -- -std=c++17
clean:
	rm -f tests *.gcno *.gcda *.gcov
benchmark: benchmark.cpp $(SRC)
	$(CXX) -std=c++17 -O2 $^ -o $@
.PHONY: sanitize analyze
sanitize:
	$(CXX) $(FLAGS) -fsanitize=address,undefined -fno-omit-frame-pointer tests.cpp $(SRC) -o tests-sanitize
	ASAN_OPTIONS=detect_leaks=1 ./tests-sanitize
analyze:
	clang++ --analyze -std=c++17 $(SRC)

.PHONY: gtest catch2 frameworks
GTEST_LIBS ?= -lgtest_main -lgtest -pthread
gtest: gtest_tests.cpp $(SRC)
	$(CXX) $(FLAGS) $^ $(GTEST_LIBS) -o tests-gtest
	./tests-gtest
catch2: catch_tests.cpp $(SRC)
	$(CXX) $(FLAGS) $^ -lCatch2Main -lCatch2 -o tests-catch2
	./tests-catch2
frameworks: gtest catch2

.PHONY: coverage-gtest coverage-catch2 coverage-frameworks
coverage-gtest:
	mkdir -p .coverage-gtest
	cd .coverage-gtest && $(CXX) $(FLAGS) --coverage ../gtest_tests.cpp $(addprefix ../,$(SRC)) $(GTEST_LIBS) -o runner
	cd .coverage-gtest && rm -f *.gcda *.gcov && ./runner && gcov -b runner-*.gcno && python3 ../coverage.py --output ../coverage-gtest.html --minimum 85
coverage-catch2:
	mkdir -p .coverage-catch2
	cd .coverage-catch2 && $(CXX) $(FLAGS) --coverage ../catch_tests.cpp $(addprefix ../,$(SRC)) -lCatch2Main -lCatch2 -o runner
	cd .coverage-catch2 && rm -f *.gcda *.gcov && ./runner && gcov -b runner-*.gcno && python3 ../coverage.py --output ../coverage-catch2.html --minimum 85
coverage-frameworks: coverage coverage-gtest coverage-catch2

# Isolated runs: the opposite probing mode is not executed.
.PHONY: coverage-modes
coverage-modes: coverage-frameworks
	@set -e; for mode in linear double; do \
	 rm -f tests-*.gcda *.gcov; ./tests --run_test=$${mode}_mode; gcov tests-*.gcno >/dev/null; python3 coverage.py --only OpenTable.h --output coverage-boost-$$mode.html; \
	 (cd .coverage-gtest && rm -f *.gcda *.gcov && ./runner --gtest_filter=Lab3.$${mode}_mode && gcov runner-*.gcno >/dev/null && python3 ../coverage.py --only OpenTable.h --output ../coverage-gtest-$$mode.html); \
	 (cd .coverage-catch2 && rm -f *.gcda *.gcov && ./runner $${mode}_mode && gcov runner-*.gcno >/dev/null && python3 ../coverage.py --only OpenTable.h --output ../coverage-catch2-$$mode.html); \
	done

.PHONY: file-demo
file-demo: demo/file_demo.cpp $(SRC) $(wildcard *.h)
	$(CXX) $(FLAGS) demo/file_demo.cpp $(SRC) -o file-demo
