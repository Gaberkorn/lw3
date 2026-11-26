cmake_minimum_required(VERSION 3.20)
project(UnitTests CXX)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
find_program(CPPLINT_EXECUTABLE cpplint)
if(CPPLINT_EXECUTABLE)
    set(CMAKE_CXX_CPPLINT "&{CPPLINT_EXECUTABLE};--quiet;--linelength=100")
endif()

option(ENABLE_COVERAGE "Enable code coverage reporting" OFF)

if(ENABLE_COVERAGE)
    if(CMAKE_CXX_COMPILER_ID MATCHES "GNU|Clang")
        add_compile_options(-O0 -g --coverage)
        add_link_options(--coverage)
    else()
        message(FATAL_ERROR "Code coverage requires GCC or Clang")
    endif()
endif()

include(FetchContent)
FetchContent_Declare(
  googletest
  GIT_REPOSITORY https://github.com/google/googletest.git
  GIT_TAG        v1.18.0
)
set(gtest_force_shared_crt ON CACHE BOOL "" FORCE)
FetchContent_MakeAvailable(googletest)

# Array
add_library(array_lib src/array.cpp)
target_include_directories(array_lib PUBLIC ${CMAKE_CURRENT_SOURCE_DIR}/include)
# Linked List
add_library(linkedlist_lib src/linkedlist.cpp)
target_include_directories(linkedlist_lib PUBLIC ${CMAKE_CURRENT_SOURCE_DIR}/include)
# Double Linked List
add_library(doublelinkedlist_lib src/doublelinkedlist.cpp)
target_include_directories(doublelinkedlist_lib PUBLIC ${CMAKE_CURRENT_SOURCE_DIR}/include)
# Stack
add_library(stack_lib src/stack.cpp)
target_include_directories(stack_lib PUBLIC ${CMAKE_CURRENT_SOURCE_DIR}/include)
# Queue
add_library(queue_lib src/queue.cpp)
target_include_directories(queue_lib PUBLIC ${CMAKE_CURRENT_SOURCE_DIR}/include)
# Hash Table
add_library(hashtable_lib src/htable.cpp)
target_include_directories(hashtable_lib PUBLIC ${CMAKE_CURRENT_SOURCE_DIR}/include)
# Cuckoo Table
add_library(cuckoo_lib src/cuckoo.cpp)
target_include_directories(cuckoo_lib PUBLIC ${CMAKE_CURRENT_SOURCE_DIR}/include)
# AVL tree
add_library(avltree_lib src/avltree.cpp)
target_include_directories(avltree_lib PUBLIC ${CMAKE_CURRENT_SOURCE_DIR}/include)

enable_testing()
# Array unit tests
add_executable(array_test array_test.cpp)
target_link_libraries(array_test PRIVATE array_lib GTest::gtest_main)
# Linked List unit tests
add_executable(linkedlist_test linkedlist_test.cpp)
target_link_libraries(linkedlist_test PRIVATE linkedlist_lib GTest::gtest_main)
# Double Linked List unit tests
add_executable(doublelinkedlist_test doublelinkedlist_test.cpp)
target_link_libraries(doublelinkedlist_test PRIVATE doublelinkedlist_lib GTest::gtest_main)
# Stack unit tests
add_executable(stack_test stack_test.cpp)
target_link_libraries(stack_test PRIVATE stack_lib GTest::gtest_main)
# Queue unit tests
add_executable(queue_test queue_test.cpp)
target_link_libraries(queue_test PRIVATE queue_lib GTest::gtest_main)
# Hash Table unit tests
add_executable(hashtable_test hashtable_test.cpp)
target_link_libraries(hashtable_test PRIVATE hashtable_lib GTest::gtest_main)
# Cuckoo Table unit tests
add_executable(cuckoo_test cuckoo_test.cpp)
target_link_libraries(cuckoo_test PRIVATE cuckoo_lib GTest::gtest_main)
# AVL tree unit tests
add_executable(avltree_test avltree_test.cpp)
target_link_libraries(avltree_test PRIVATE avltree_lib GTest::gtest_main)

include(GoogleTest)
gtest_discover_tests(array_test)
gtest_discover_tests(linkedlist_test)
gtest_discover_tests(doublelinkedlist_test)
gtest_discover_tests(stack_test)
gtest_discover_tests(queue_test)
gtest_discover_tests(hashtable_test)
gtest_discover_tests(cuckoo_test)
gtest_discover_tests(avltree_test)

if(ENABLE_COVERAGE)
    find_program(LCOV_PATH lcov REQUIRED)
    find_program(GENHTML_PATH genhtml REQUIRED)

    add_custom_target(coverage
        COMMAND ${LCOV_PATH} --zerocounters --directory .
		
        COMMAND ${CMAKE_CTEST_COMMAND}
        COMMAND ${LCOV_PATH} --capture --directory . --output-file coverage.info --ignore-errors mismatch,gcov,source
        COMMAND ${LCOV_PATH} --remove coverage.info '/usr/*' '*/_deps/*' '*/tests/*' --output-file coverage_filtered.info --ignore-errors unused,empty
        COMMAND ${GENHTML_PATH} coverage_filtered.info --output-directory coverage_html --ignore-errors source
        WORKING_DIRECTORY ${CMAKE_BINARY_DIR}
        DEPENDS array_test linkedlist_test doublelinkedlist_test stack_test queue_test hashtable_test cuckoo_test avltree_test
        COMMENT "Generating HTML code coverage report..."
    )
endif()
