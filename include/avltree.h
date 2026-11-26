#ifndef AVLTREE_H
#define AVLTREE_H
#include <string>
#include <fstream>
#include <iostream>
#include <sstream>

using namespace std;

class AVLTree
{
private:
    struct TreeNode
    {
        int data;
        int height;
        TreeNode *left;
        TreeNode *right;
        explicit TreeNode(int val) : data(val), height(1), left(nullptr), right(nullptr) {}
    };
    int height(TreeNode *node) const;
    void updateHeight(TreeNode *node) const;
    int balanceFactor(TreeNode *node) const;
    TreeNode *rotateRight(TreeNode *y);
    TreeNode *rotateLeft(TreeNode *x);
    TreeNode *balance(TreeNode *node);
    TreeNode *inserTreeNode(TreeNode *node, int value);
    TreeNode *deleteNode(TreeNode *node, int value, int &out, bool &deleted);
    TreeNode *findMin(TreeNode *node);
    void clear(TreeNode *node);
    void inorder(TreeNode *node) const;
    void preorder(TreeNode *node) const;
    void postorder(TreeNode *node) const;
    void bfs(TreeNode *node) const;
    void saveNode(TreeNode *node, ofstream &file) const;

    TreeNode *root;
    int size;
public:
    AVLTree() : root(nullptr), size(0) {}
    ~AVLTree() { clear(root); }

    void insert(int value);
    bool search(int value) const;

    bool del(int value, int &out)
    {
        bool deleted = false;
        root = deleteNode(root, value, out, deleted);
        if (deleted)
        {
            size--;
        }
        return deleted;
    }

    void printInorder() const 
    {
        inorder(root);
        cout << "\n";
    }
    void printPreorder() const
    {
        preorder(root);
        cout << "\n";
    }
    void printPostorder() const
    {
        postorder(root);
        cout << "\n";
    }
    void printBFS() const
    {
        if (root == nullptr)
        {
            cout << "\n";
            return;
        }
        bfs(root);
        cout << "\n";
    }

    bool isEmpty() const { return root == nullptr; }
    int getSize() const { return size; }

    void writeTreeToStr(TreeNode *currentNode, std::string &filestream) const;

    void saveToBinary(const string &filestream) const;
    void loadFromBinary(const string &filestream);
    void saveToFile(const std::string& filename) const;
    void loadFromFile(const std::string& filename);
};
#endif