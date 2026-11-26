#include "htable.h"
#include <string>
#include <gtest/gtest.h>

using namespace std;

class HTableTest : public testing::Test
{
protected:
    HTable ht{10};
    string out;
};

TEST_F(HTableTest, IsInitiallyEmpty)
{
    EXPECT_TRUE(ht.isEmpty());
    EXPECT_EQ(ht.getSize(), 0);
    EXPECT_FALSE(ht.get("INIT", out));
    EXPECT_FALSE(ht.del("INIT"));
    EXPECT_FALSE(ht.contains("INIT"));
    ht.print();
}

TEST_F(HTableTest, AddOperation)
{
    ht.add("1st", "10");
    ht.add("2nd", "20");

    EXPECT_EQ(ht.getSize(), 2);
    EXPECT_TRUE(ht.get("1st", out));
    EXPECT_EQ(out, "10");
    EXPECT_TRUE(ht.contains("2nd"));
    EXPECT_FALSE(ht.contains("not_there"));
}

TEST_F(HTableTest, UpdateKey)
{
    ht.add("key", "10");
    ht.add("key", "100");

    EXPECT_EQ(ht.getSize(), 1);
    ht.get("key", out);
    EXPECT_EQ(out, "100");
}

TEST_F(HTableTest, DelOperation)
{
    ht.add("1st", "10");
    ht.add("2nd", "20");

    EXPECT_TRUE(ht.del("1st"));
    EXPECT_EQ(ht.getSize(), 1);
    EXPECT_FALSE(ht.contains("1st"));

    EXPECT_TRUE(ht.del("2nd"));
    EXPECT_TRUE(ht.isEmpty());
}

TEST_F(HTableTest, HTSolveCollision)
{
    ht.add("XY", "1st");
    ht.add("YX", "2nd");

    EXPECT_EQ(ht.getSize(), 2);
    EXPECT_TRUE(ht.get("XY", out));
    EXPECT_EQ(out, "1st");
    EXPECT_TRUE(ht.get("YX", out));
    EXPECT_EQ(out, "2nd");

    EXPECT_EQ(ht.del("XY"), true);
    EXPECT_EQ(ht.contains("YX"), true);
}

TEST_F(HTableTest, HTInBinary)
{
    ht.add("key1", "val1");
    ht.add("key2", "val2");
    ht.saveToBinary("test_ht.bin");

    HTable ht2{10};
    ht2.loadFromBinary("test_ht.bin");

    EXPECT_EQ(ht2.getSize(), 2);
    string out;
    ht2.get("key1", out);
    EXPECT_EQ(out, "val1");
}

TEST_F(HTableTest, HTInFile)
{
    ht.add("key1", "val1");
    ht.add("key2", "val2");
    ht.saveToFile("test_ht.txt");

    HTable ht2{10};
    ht2.loadFromFile("test_ht.txt");

    EXPECT_EQ(ht2.getSize(), 2);
    string out;
    ht2.get("key1", out);
    EXPECT_EQ(out, "val1");
}