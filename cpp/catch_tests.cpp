#include <catch2/catch_test_macros.hpp>
#define LAB_CHECK(x) CHECK(x)
#define LAB_EQUAL(a,b) CHECK((a)==(b))
#define LAB_THROW(a,b) CHECK_THROWS_AS(a,b)
#include "framework_cases.h"
TEST_CASE("array") { case_array(); }
TEST_CASE("lists") { case_lists(); }
TEST_CASE("stack_queue") { case_stack_queue(); }
TEST_CASE("tree") { case_tree(); }
TEST_CASE("hash") { case_hash(); }
TEST_CASE("serialization") { case_serialization(); }
TEST_CASE("objects") { case_objects(); }
TEST_CASE("empty_objects") { case_empty_objects(); }


TEST_CASE("linear_mode") { case_mode(false); }
TEST_CASE("double_mode") { case_mode(true); }
TEST_CASE("file_serialization") { case_file_serialization(); }
