#include "stack.h"
#include <string>
#include <gtest/gtest.h>

using namespace std;

class StackTest : public testing::Test
{
protected:
    Stack s;
    string out;
};

TEST_F(StackTest, IsInitallyEmpty)
{
    EXPECT_TRUE(s.isEmpty());
    EXPECT_EQ(s.getSize(), 0);
}

TEST_F(StackTest, PushOperation)
{
    s.push("NSTU");
    s.push("NETI");
    EXPECT_FALSE(s.isEmpty());
    EXPECT_EQ(s.getSize(), 2);
}

TEST_F(StackTest, PopOperation)
{
    s.push("1st");
    s.push("2nd");

    EXPECT_TRUE(s.pop(out));
    EXPECT_EQ(out, "2nd");
    EXPECT_TRUE(s.pop(out));
    EXPECT_EQ(out, "1st");

    EXPECT_FALSE(s.pop(out));
}

TEST_F(StackTest, GetHead)
{
    s.push("top");
    EXPECT_TRUE(s.get(out));
    EXPECT_EQ(out, "top");
    EXPECT_EQ(s.getSize(), 1);
}

TEST_F(StackTest, StackInBinary)
{
    s.push("1st_word");
    s.push("2nd_word");
    s.saveToBinary("test_stack.bin");

    Stack s2;
    s2.loadFromBinary("test_stack.bin");

    EXPECT_EQ(s2.getSize(), 2);
    s2.pop(out);
    EXPECT_EQ(out, "2nd_word");
    s2.pop(out);
    EXPECT_EQ(out, "1st_word"); 
}

TEST_F(StackTest, StackInFile)
{
    s.push("1st_word");
    s.push("2nd_word");
    s.saveToFile("test_stack.txt");

    Stack s2;
    s2.loadFromFile("test_stack.txt");

    EXPECT_EQ(s2.getSize(), 2);
    s2.pop(out);
    EXPECT_EQ(out, "2nd_word");
    s2.pop(out);
    EXPECT_EQ(out, "1st_word"); 
}