#include "cuckoo.h"
#include <string>
#include <gtest/gtest.h>

using namespace std;

class CuckooTableTest : public testing::Test
{
protected:
    CuckooTable ct{5};
    string out;
};

TEST_F(CuckooTableTest, IsInitiallyEmpty)
{
    EXPECT_TRUE(ct.isEmpty());
    EXPECT_EQ(ct.getSize(), 0);
    EXPECT_FALSE(ct.get("student", out));
    EXPECT_FALSE(ct.del("student"));
    EXPECT_FALSE(ct.contains("student"));
    ct.print();
}

TEST_F(CuckooTableTest, AddOperationAndUpdate)
{
    ct.add("1st", "10");
    ct.add("2nd", "20");
    EXPECT_EQ(ct.getSize(), 2);

    EXPECT_TRUE(ct.get("1st", out));
    EXPECT_EQ(out, "10");

    EXPECT_TRUE(ct.get("2nd", out));
    EXPECT_EQ(out, "20");

    ct.add("1st", "99");
    ct.get("1st", out);
    EXPECT_EQ(out, "99");
}

TEST_F(CuckooTableTest, DelOperationAndRehash)
{
    ct.add("a", "1");
    ct.add("b", "2");
    ct.add("c", "3");

    EXPECT_TRUE(ct.del("b"));
    EXPECT_FALSE(ct.contains("b"));
    EXPECT_TRUE(ct.contains("a"));
    EXPECT_TRUE(ct.contains("c"));

    ct.add("d", "4");
    ct.add("e", "5");
    ct.del("e");

    ct.add("1", "one");
    ct.add("2", "two");
    ct.add("3", "three");
    ct.add("4", "four");
    ct.add("5", "five");
    ct.add("6", "six");
    ct.add("7", "seven");
    EXPECT_TRUE(ct.getSize() > 5);
    ct.get("7", out);
    EXPECT_EQ(out, "seven");
}

TEST_F(CuckooTableTest, CuckooInBinary)
{
    ct.add("key1", "val1");
    ct.add("key2", "val2");
    ct.saveToBinary("test_cuckoo.txt");

    CuckooTable ct2{5};
    ct2.loadFromBinary("test_cuckoo.txt");

    EXPECT_EQ(ct2.getSize(), 2);
    string out;
    ct2.get("key1", out);
    EXPECT_EQ(out, "val1");
}

TEST_F(CuckooTableTest, CuckooInFile)
{
    ct.add("key1", "val1");
    ct.add("key2", "val2");
    ct.saveToFile("test_cuckoo.txt");

    CuckooTable ct2{5};
    ct2.loadFromFile("test_cuckoo.txt");

    EXPECT_EQ(ct2.getSize(), 2);
    string out;
    ct2.get("key1", out);
    EXPECT_EQ(out, "val1");
}