#include "queue.h"
#include <string>
#include <gtest/gtest.h>

using namespace std;

class QueueTest : public testing::Test
{
protected:
    Queue q;
    string out;
};

TEST_F(QueueTest, isInitiallyEmpty)
{
    EXPECT_EQ(q.isEmpty(), true);
    EXPECT_EQ(q.getSize(), 0);
    EXPECT_EQ(q.pop(out), false);
    EXPECT_EQ(q.get(out), false);
    q.print();
}

TEST_F(QueueTest, FIFO_Operations)
{
    q.push("first");
    q.push("second");
    q.push("third");

    EXPECT_EQ(q.getSize(), 3);
    q.print();

    EXPECT_EQ(q.pop(out), true);
    EXPECT_EQ(out, "first");

    EXPECT_EQ(q.pop(out), true);
    EXPECT_EQ(out, "second");
}

TEST_F(QueueTest, GetOperation)
{
    q.push("apple");
    EXPECT_EQ(q.get(out), true);
    EXPECT_EQ(out, "apple");
    EXPECT_EQ(q.getSize(), 1);
}

TEST_F(QueueTest, DeleteOnly)
{
    q.push("only_one");
    EXPECT_EQ(q.pop(out), true);
    EXPECT_EQ(out, "only_one");
    EXPECT_EQ(q.isEmpty(), true);

    q.push("new");
    EXPECT_EQ(q.get(out), true);
    EXPECT_EQ(out, "new");
}

TEST_F(QueueTest, QueueInBinary)
{
    q.push("first");
    q.push("second");
    q.push("third");
    q.saveToBinary("test_queue.bin");

    Queue q2;
    q2.loadFromBinary("test_queue.bin");

    EXPECT_EQ(q2.getSize(), 3);
    string out;
    q2.pop(out);
    EXPECT_EQ(out, "first");
    q2.pop(out);
    EXPECT_EQ(out, "second");
    EXPECT_EQ(q2.getSize(), 1);
}

TEST_F(QueueTest, QueueInFile)
{
    q.push("1word");
    q.push("2word");
    q.push("3word");
    q.saveToFile("test_queue.txt");

    Queue q2;
    q2.loadFromFile("test_queue.txt");

    EXPECT_EQ(q2.getSize(), 3);
    string out;
    q2.pop(out);
    EXPECT_EQ(out, "1word");
    q2.pop(out);
    EXPECT_EQ(out, "2word");
    EXPECT_EQ(q2.getSize(), 1);
}