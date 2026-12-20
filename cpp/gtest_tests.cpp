#include <gtest/gtest.h>
#define LAB_CHECK(x) EXPECT_TRUE(x)
#define LAB_EQUAL(a,b) EXPECT_EQ(a,b)
#define LAB_THROW(a,b) EXPECT_THROW(a,b)
#include "framework_cases.h"
TEST(Lab3, array) { case_array(); }
TEST(Lab3, lists) { case_lists(); }
TEST(Lab3, stack_queue) { case_stack_queue(); }
TEST(Lab3, tree) { case_tree(); }
TEST(Lab3, hash) { case_hash(); }
TEST(Lab3, serialization) { case_serialization(); }
TEST(Lab3, objects) { case_objects(); }
TEST(Lab3, empty_objects) { case_empty_objects(); }


TEST(Lab3, linear_mode) { case_mode(false); }
TEST(Lab3, double_mode) { case_mode(true); }
TEST(Lab3, file_serialization) { case_file_serialization(); }
