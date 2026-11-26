#include "array.h"
#include <string>
#include <gtest/gtest.h>
//cmake -B build -DENABLE_COVERAGE=ON
//cmake --build build | cmake --build build --target coverage
//ctest --test-dir build --output-on-failure
using namespace std;

class ArrayTest : public testing::Test {
protected:
    Array a;
    string out;
};

TEST_F(ArrayTest, IsEmptyInitially) {
    EXPECT_TRUE(a.isEmpty());
    EXPECT_EQ(a.getSize(), 0);
    EXPECT_EQ(a.getCapacity(), 4);

    EXPECT_FALSE(a.get(0, out));
}

TEST_F(ArrayTest, PushOperation) {
    a.push("111");
    a.push("222");
    EXPECT_FALSE(a.isEmpty());
    EXPECT_EQ(a.getSize(), 2);
    
    EXPECT_TRUE(a.get(0, out));
    EXPECT_EQ(out, "111");
    EXPECT_TRUE(a.get(1, out));
    EXPECT_EQ(out, "222");
}

TEST_F(ArrayTest, IncreasingSize) {
    a.push("1");
    a.push("2");
    a.push("3");
    a.push("4");
    EXPECT_EQ(a.getCapacity(), 4);

    a.push("5");
    EXPECT_EQ(a.getSize(), 5);
    EXPECT_EQ(a.getCapacity(), 8);

    a.push("6");
    a.push("7");
    a.push("8");
    a.pushAt("9", 8);
    EXPECT_EQ(a.getSize(), 9);
    EXPECT_EQ(a.getCapacity(), 16);
}

TEST_F(ArrayTest, InsertOperation) {
    EXPECT_THROW(a.pushAt("throw", 1), runtime_error);
    a.push("a");
    a.push("s");
    a.pushAt("b", 1);
    EXPECT_EQ(a.getSize(), 3);
    
    a.get(1, out);
    EXPECT_EQ(out, "b");
}

TEST_F(ArrayTest, ReplaceOperation) {
    a.push("neti");
    a.set(0, "nstu");
    a.get(0, out);
    EXPECT_THROW(a.set(999, "throw"), runtime_error);
    EXPECT_EQ(out, "nstu");
}

TEST_F(ArrayTest, DeleteOperation) {
    a.push("fst");
    a.pushAt("odd", 1);
    a.push("snd");

    EXPECT_TRUE(a.del(1, out));
    EXPECT_EQ(out, "odd");
    EXPECT_EQ(a.getSize(), 2);
    EXPECT_FALSE(a.del(-1, out));
}

TEST_F(ArrayTest, ArrayInBinary) {
    a.push("testline1");
    a.push("testline2");
    a.pushAt("testline3", 2);
    a.saveToBinary("test_array.bin");

    Array a2;
    a2.loadFromBinary("test_array.bin");

    EXPECT_TRUE(a2.get(0, out));
    EXPECT_EQ(out, "testline1");
    EXPECT_TRUE(a2.get(1, out));
    EXPECT_EQ(out, "testline2");
    EXPECT_TRUE(a2.get(2, out));
    EXPECT_EQ(out, "testline3");

    EXPECT_EQ(a2.getSize(), 3);
}

TEST_F(ArrayTest, ArrayInFile) {
    a.pushAt("testline1", 0);
    a.push("testline2");
    a.pushAt("testline3", 2);
    a.saveToFile("test_array.txt");

    Array a2;
    a2.loadFromFile("test_array.txt");

    EXPECT_TRUE(a2.get(0, out));
    EXPECT_EQ(out, "testline1");
    EXPECT_TRUE(a2.get(1, out));
    EXPECT_EQ(out, "testline2");
    EXPECT_TRUE(a2.get(2, out));
    EXPECT_EQ(out, "testline3");

    EXPECT_EQ(a2.getSize(), 3);
}