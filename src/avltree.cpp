#include "avltree.h"
#include <iostream>
#include <algorithm>
#include <fstream>

using namespace std;

void AVLTree::clear(TreeNode *node)
{
    if (node == nullptr)
        return;

    clear(node->left);
    clear(node->right);
    delete node;
}

int AVLTree::height(TreeNode *node) const
{
    return (node == nullptr) ? 0 : node->height;
}

void AVLTree::updateHeight(TreeNode *node) const
{
    if (node != nullptr)
    {
        node->height = 1 + max(height(node->left), height(node->right));
    }
}

int AVLTree::balanceFactor(TreeNode *node) const
{
    if (node == nullptr)
        return 0;
    return height(node->left) - height(node->right);
}

AVLTree::TreeNode *AVLTree::rotateRight(TreeNode *y)
{
    AVLTree::TreeNode *x = y->left;
    AVLTree::TreeNode *B = x->right;
    x->right = y;
    y->left = B;
    updateHeight(y);
    updateHeight(x);
    return x;
}

AVLTree::TreeNode *AVLTree::rotateLeft(TreeNode *x)
{
    AVLTree::TreeNode *y = x->right;
    AVLTree::TreeNode *B = y->left;
    y->left = x;
    x->right = B;
    updateHeight(x);
    updateHeight(y);
    return y;
}

AVLTree::TreeNode *AVLTree::balance(TreeNode *node)
{
    if (node == nullptr)
        return nullptr;
    updateHeight(node);
    int bf = balanceFactor(node);

    if (bf > 1 && balanceFactor(node->left) >= 0)
        return rotateRight(node);
    if (bf > 1 && balanceFactor(node->left) < 0)
    {
        node->left = rotateLeft(node->left);
        return rotateRight(node);
    }
    if (bf < -1 && balanceFactor(node->right) <= 0)
        return rotateLeft(node);
    if (bf < -1 && balanceFactor(node->right) > 0)
    {
        node->right = rotateRight(node->right);
        return rotateLeft(node);
    }
    return node;
}

AVLTree::TreeNode *AVLTree::inserTreeNode(TreeNode *node, int value)
{
    if (node == nullptr)
        return new TreeNode(value);
    if (value < node->data)
    {
        node->left = inserTreeNode(node->left, value);
    }
    else if (value > node->data)
    {
        node->right = inserTreeNode(node->right, value);
    }
    else
    {
        return node;
    }
    return balance(node);
}

void AVLTree::insert(int value)
{
    if (search(value))
    {
        return;
    }
    root = inserTreeNode(root, value);
    size++;
}

bool AVLTree::search(int value) const
{
    TreeNode *cur = root;
    while (cur != nullptr)
    {
        if (value == cur->data)
            return true;
        if (value < cur->data)
        {
            cur = cur->left;
        }
        else
        {
            cur = cur->right;
        }
    }
    return false;
}

AVLTree::TreeNode *AVLTree::findMin(TreeNode *node)
{
    while (node->left != nullptr)
    {
        node = node->left;
    }
    return node;
}

AVLTree::TreeNode *AVLTree::deleteNode(TreeNode *node, int value, int &out, bool &deleted)
{
    if (node == nullptr)
        return nullptr;
    if (value < node->data)
    {
        node->left = deleteNode(node->left, value, out, deleted);
    }
    else if (value > node->data)
    {
        node->right = deleteNode(node->right, value, out, deleted);
    }
    else
    {
        if (!deleted)
        {
            out = node->data;
            deleted = true;
        }

        if (node->left == nullptr || node->right == nullptr)
        {
            TreeNode *child = (node->left != nullptr) ? node->left : node->right;
            if (child == nullptr)
            {
                delete node;
                return nullptr;
            }
            delete node;
            return child;
        }
        else
        {
            TreeNode *successor = findMin(node->right);
            node->data = successor->data;
            node->right = deleteNode(node->right, successor->data, out, deleted);
        }
    }
    return balance(node);
}

void AVLTree::bfs(TreeNode *node) const
{
    if (node == nullptr)
        return;

    TreeNode **queue = new TreeNode *[size * 2];
    int head = 0;
    int tail = 0;

    queue[tail++] = node;

    while (head < tail)
    {
        TreeNode *cur = queue[head++];
        cout << cur->data << " ";

        if (cur->left != nullptr)
            queue[tail++] = cur->left;
        if (cur->right != nullptr)
            queue[tail++] = cur->right;
    }

    delete[] queue;
}

void AVLTree::inorder(TreeNode *node) const
{
    if (node == nullptr)
        return;
    inorder(node->left);
    cout << node->data << " ";
    inorder(node->right);
}

void AVLTree::preorder(TreeNode *node) const
{
    if (node == nullptr)
        return;
    cout << node->data << " ";
    preorder(node->left);
    preorder(node->right);
}

void AVLTree::postorder(TreeNode *node) const
{
    if (node == nullptr)
        return;
    postorder(node->left);
    postorder(node->right);
    cout << node->data << " ";
}

void AVLTree::saveNode(AVLTree::TreeNode *node, ofstream &file) const
{
    if (node == nullptr)
        return;
    file.write(reinterpret_cast<const char *>(&node->data), sizeof(node->data));
    saveNode(node->left, file);
    saveNode(node->right, file);
}

void AVLTree::saveToBinary(const string &filename) const
{
    ofstream file(filename, ios::binary);
    if (!file.is_open())
        return;
    file.write(reinterpret_cast<const char *>(&size), sizeof(size));
    saveNode(root, file);
    file.close();
}

void AVLTree::loadFromBinary(const string &filename)
{
    ifstream file(filename, ios::binary);
    if (!file.is_open())
        return;
    clear(root);
    root = nullptr;
    size = 0;

    int new_size = 0;
    if (!file.read(reinterpret_cast<char *>(&new_size), sizeof(new_size)))
        return;

    for (int i = 0; i < new_size; i++)
    {
        int val;
        file.read(reinterpret_cast<char *>(&val), sizeof(val));
        insert(val);
    }
    file.close();
}

void AVLTree::writeTreeToStr(TreeNode *currentNode, string &filestream) const
{
    if (currentNode == nullptr)
    {
        filestream = filestream + "# ";
        return;
    }
    filestream = filestream + to_string(currentNode->data) + " ";
    writeTreeToStr(currentNode->left, filestream);
    writeTreeToStr(currentNode->right, filestream);
}

void AVLTree::saveToFile(const string &filename) const
{
    if (isEmpty())
        throw runtime_error("Tree is empty");

    ofstream file(filename);
    if (!file.is_open())
        throw runtime_error("Failed to open file");

    string filestream;
    writeTreeToStr(root, filestream);
    file << filestream;
}

void AVLTree::loadFromFile(const string &filename)
{
    ifstream file(filename);
    if (!file.is_open())
        throw runtime_error("Failed to open file");

    string line;
    if (getline(file, line))
    {
        stringstream ss(line);
        string inputData;
        string emptySlot = {'#'};
        bool badInput = false;

        while (ss >> inputData)
        {
            if (inputData == emptySlot)
                continue;

            else
            {
                try
                {
                    insert(stoi(inputData));
                }
                catch (...)
                {
                    throw runtime_error("Can't insert non-integar");
                }
            }
        }
    }
}