#include "avltree.h"
#include <string>
#include <gtest/gtest.h>

using namespace std;

class AVLTreeTest : public testing::Test
{
protected:
    AVLTree tree;
    int out;
};

TEST_F(AVLTreeTest, IsInitallyEmpty)
{
    EXPECT_TRUE(tree.isEmpty());
    EXPECT_EQ(tree.getSize(), 0);
    EXPECT_FALSE(tree.search(10));
    EXPECT_FALSE(tree.del(10, out));

    tree.printInorder();
    tree.printPreorder();
    tree.printPostorder();
}

TEST_F(AVLTreeTest, InsertionOperationLLRotation)
{
    tree.insert(50);
    tree.insert(30);
    tree.insert(70);
    tree.insert(20);
    tree.printBFS();
    EXPECT_EQ(tree.getSize(), 4);

    tree.insert(10);
    tree.printBFS();
    EXPECT_EQ(tree.getSize(), 5);
}

TEST_F(AVLTreeTest, InsertionOperationRRRotation)
{
    tree.insert(30);
    tree.insert(20);
    tree.insert(50);
    tree.insert(10);
    tree.insert(40);
    tree.insert(70);
    tree.insert(80);
    tree.insert(90);
}

TEST_F(AVLTreeTest, InsertionOperationLRRotation)
{
    tree.insert(50);
    tree.insert(20);
    tree.insert(70);
    tree.insert(10);
    tree.insert(30);
    tree.insert(40);
}

TEST_F(AVLTreeTest, InsertionOperationRLRotation)
{
    tree.insert(30);
    tree.insert(20);
    tree.insert(50);
    tree.insert(40);
    tree.insert(80);
    tree.insert(35);
}

TEST_F(AVLTreeTest, DelOperation)
{
    tree.insert(10);
    tree.insert(5);
    tree.insert(15);
    tree.insert(2);
    tree.insert(7);

    EXPECT_EQ(tree.del(2, out), true);
    EXPECT_EQ(out, 2);

    EXPECT_EQ(tree.del(5, out), true);
    EXPECT_EQ(out, 5);

    EXPECT_EQ(tree.del(10, out), true);
    EXPECT_EQ(out, 10);

    EXPECT_EQ(tree.del(99, out), false);

    tree.del(7, out);
    tree.del(15, out);
    EXPECT_EQ(tree.isEmpty(), true);
}

TEST_F(AVLTreeTest, DublicateNodes)
{
    tree.insert(1);
    tree.insert(1);
    EXPECT_EQ(tree.getSize(), 1);
}

TEST_F(AVLTreeTest, AVLTreeInBinary)
{
    tree.insert(10);
    tree.insert(5);
    tree.insert(15);
    tree.saveToBinary("test_avl.bin");

    AVLTree tree2;
    tree2.loadFromBinary("test_avl.bin");

    EXPECT_EQ(tree2.getSize(), 3);
    EXPECT_TRUE(tree2.search(10));
    EXPECT_TRUE(tree2.search(5));
    EXPECT_FALSE(tree2.search(99));
}

TEST_F(AVLTreeTest, AVLTreeInFile) {
    tree.insert(10);
    tree.insert(5);
    tree.insert(15);
    tree.printInorder();
    tree.printPostorder();
    tree.printPreorder();

    tree.saveToFile("test_avl.txt");

    AVLTree tree2;
    tree2.loadFromFile("test_avl.txt");

    EXPECT_EQ(tree2.getSize(), 3);
    EXPECT_TRUE(tree2.search(10));
    EXPECT_TRUE(tree2.search(5));
    EXPECT_FALSE(tree2.search(99));
}