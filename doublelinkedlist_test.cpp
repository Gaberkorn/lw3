#include "doublelinkedlist.h"
#include <string>
#include <gtest/gtest.h>

using namespace std;

class DLLTest : public testing::Test {
protected:
    DoubleLinkedList l;
    string out;
};

TEST_F(DLLTest, IsEmptyInitially) {
    EXPECT_EQ(l.isEmpty(), true);
    EXPECT_EQ(l.getSize(), 0);
    EXPECT_EQ(l.delHead(out), false);
    EXPECT_EQ(l.delTail(out), false);
    EXPECT_THROW(l.delValue("false", out), runtime_error);
    EXPECT_EQ(l.getHead(out), false);
    EXPECT_EQ(l.getTail(out), false);
    EXPECT_EQ(l.search("wrong"), false);

    l.print();
}

TEST_F(DLLTest, PushOperations) {
    l.pushHead("1st");
    l.pushTail("4th");
    l.pushBefore("4th", "2nd");
    l.pushAfter("2nd", "3rd");

    EXPECT_EQ(l.getSize(), 4);
    EXPECT_EQ(l.getHead(out), true);
    EXPECT_EQ(out, "1st");
    EXPECT_EQ(l.getTail(out), true);
    EXPECT_EQ(out, "4th");
    EXPECT_EQ(l.search("2nd"), true);
    EXPECT_EQ(l.search("3rd"), true);

    EXPECT_THROW(l.pushAfter("999", "6th"), runtime_error);
    EXPECT_THROW(l.pushBefore("999", "7th"), runtime_error);

    l.pushBefore("1st", "zero");
    EXPECT_EQ(l.getHead(out), true);
    EXPECT_EQ(out, "zero");
}

TEST_F(DLLTest, DelOperations) {
    l.pushTail("1");
    l.pushTail("2");
    l.pushTail("3");
    l.pushTail("4");
    l.pushTail("5");
    l.pushTail("6");

    EXPECT_EQ(l.delHead(out), true);
    EXPECT_EQ(out, "1");
    EXPECT_EQ(l.delTail(out), true);
    EXPECT_EQ(out, "6");
    EXPECT_EQ(l.delBefore("5", out), true);
    EXPECT_EQ(out, "4");
    EXPECT_EQ(l.delAfter("2", out), true);
    EXPECT_EQ(out, "3");
    EXPECT_EQ(l.delValue("5", out), true);
    EXPECT_EQ(out, "5");
    EXPECT_EQ(l.delValue("2", out), true);
    EXPECT_EQ(out, "2");
    EXPECT_EQ(l.isEmpty(), true);
    
    l.pushTail("1st_error");
    l.pushTail("2nd_error");
    EXPECT_THROW(l.delBefore("1st_error", out), runtime_error);
    EXPECT_THROW(l.delAfter("2nd_error", out), runtime_error);

    EXPECT_THROW(l.delBefore("not_exist", out), runtime_error);
    EXPECT_THROW(l.delAfter("not_exist", out), runtime_error);

    l.delTail(out);
    EXPECT_EQ(l.delTail(out), true);
    EXPECT_EQ(out, "1st_error");

    l.pushTail("a");
    l.pushTail("b");
    EXPECT_EQ(l.delBefore("b", out), true);
    EXPECT_EQ(out, "a");

    l.pushHead("a");
    l.pushTail("c");
    EXPECT_EQ(l.delValue("b", out), true);
    EXPECT_EQ(out, "b");
}

TEST_F(DLLTest, DLinkedListInBinary) {
        l.pushTail("X");
        l.pushTail("Y");
        l.saveToBinary("test_list.bin");

        DoubleLinkedList l2;
        l2.loadFromBinary("test_list.bin");

        EXPECT_EQ(l2.getSize(), 2);
        EXPECT_EQ(l2.search("X"), true);
        EXPECT_EQ(l2.search("Y"), true);
}

TEST_F(DLLTest, DLinkedListInFile) {
        l.pushTail("A");
        l.pushTail("B");
        l.saveToFile("test_list.txt");

        DoubleLinkedList l2;
        l2.loadFromFile("test_list.txt");

        EXPECT_EQ(l2.getSize(), 2);
        EXPECT_TRUE(l2.search("A"));
        EXPECT_TRUE(l2.search("B"));
}