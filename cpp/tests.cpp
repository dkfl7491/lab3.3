#define BOOST_TEST_MODULE Lab3
#include <boost/test/included/unit_test.hpp>
#define LAB_CHECK(x) BOOST_CHECK(x)
#define LAB_EQUAL(a,b) BOOST_CHECK_EQUAL(a,b)
#define LAB_THROW(a,b) BOOST_CHECK_THROW(a,b)
#include "framework_cases.h"
BOOST_AUTO_TEST_CASE(array) { case_array(); }
BOOST_AUTO_TEST_CASE(lists) { case_lists(); }
BOOST_AUTO_TEST_CASE(stack_queue) { case_stack_queue(); }
BOOST_AUTO_TEST_CASE(tree) { case_tree(); }
BOOST_AUTO_TEST_CASE(hash) { case_hash(); }
BOOST_AUTO_TEST_CASE(serialization) { case_serialization(); }
BOOST_AUTO_TEST_CASE(objects) { case_objects(); }
BOOST_AUTO_TEST_CASE(empty_objects) { case_empty_objects(); }


BOOST_AUTO_TEST_CASE(linear_mode) { case_mode(false); }
BOOST_AUTO_TEST_CASE(double_mode) { case_mode(true); }
BOOST_AUTO_TEST_CASE(file_serialization) { case_file_serialization(); }
