#include "linkedlist.h"
#include <fstream>
#include <sstream>
#include <iostream>

using namespace std;

LinkedList::LinkedList() : head(nullptr), size(0) {}

LinkedList::~LinkedList()
{
    while (head != nullptr)
    {
        FNode *temp = head;
        head = head->next;
        delete temp;
    }
}

void LinkedList::pushHead(const string &value)
{
    head = new FNode{value, head};
    ++size;
}

void LinkedList::pushTail(const string &value)
{
    FNode *newNode = new FNode{value, nullptr};
    if (head == nullptr)
        head = newNode;
    else
    {
        FNode *currentNode = head;
        while (currentNode->next != nullptr)
        {
            currentNode = currentNode->next;
        }

        currentNode->next = newNode;
    }
    ++size;
}

void LinkedList::pushBefore(const string &target, const string &value)
{
    FNode *currentNode = head;
    FNode *beforeCurrentNode = nullptr;

    while (currentNode != nullptr && currentNode->data != target)
    {
        beforeCurrentNode = currentNode;
        currentNode = currentNode->next;
    }

    if (currentNode == nullptr)
    {
        throw runtime_error("Target not found");
    }
    else if (currentNode == head)
    {
        head = new FNode{value, head};
        ++size;
    }
    else
    {
        FNode *newNode = new FNode{value, currentNode};
        beforeCurrentNode->next = newNode;
        ++size;
    }
}

void LinkedList::pushAfter(const string &target, const string &value)
{
    FNode *currentNode = head;
    while (currentNode != nullptr && currentNode->data != target)
    {
        currentNode = currentNode->next;
    }

    if (currentNode != nullptr)
    {
        FNode *newNode = new FNode{value, nullptr};
        newNode->next = currentNode->next;
        currentNode->next = newNode;
        ++size;
    }
    else
    {
        throw runtime_error("Index out of bounds");
    }
}

bool LinkedList::delHead(string &out)
{
    if (head == nullptr)
        return false;
    FNode *deleteNode = head;
    head = head->next;
    out = deleteNode->data;
    delete deleteNode;
    --size;
    return true;
}

bool LinkedList::delTail(string &out)
{
    if (head == nullptr)
        return false;
    FNode *currentNode = nullptr;
    FNode *beforeCurrentNode = nullptr;

    if (head->next == nullptr)
    {
        currentNode = head;
        head = nullptr;
        out = currentNode->data;
        delete currentNode;
    }
    else
    {
        currentNode = head;
        while (currentNode->next != nullptr)
        {
            beforeCurrentNode = currentNode;
            currentNode = currentNode->next;
        }
        beforeCurrentNode->next = nullptr;
        out = currentNode->data;
        delete currentNode;
    }
    --size;
    return true;
}

bool LinkedList::delBefore(const string &target, string &out)
{
    FNode *currentNode = head;
    FNode *beforeCurrentNode = nullptr;
    FNode *beforeBefore = nullptr;

    while (currentNode != nullptr && currentNode->data != target)
    {
        beforeBefore = beforeCurrentNode;
        beforeCurrentNode = currentNode;
        currentNode = currentNode->next;
    }

    if (currentNode == nullptr)
    {
        throw runtime_error("Target not found");
    }
    else if (currentNode == head)
    {
        throw runtime_error("No element before");
    }
    else if (beforeCurrentNode == head)
    {
        head = currentNode;
        out = beforeCurrentNode->data;
        delete beforeCurrentNode;
    }
    else
    {
        beforeBefore->next = currentNode;
        out = beforeCurrentNode->data;
        delete beforeCurrentNode;
    }
    --size;
    return true;
}

bool LinkedList::delAfter(const string &target, string &out)
{
    FNode *currentNode = head;

    while (currentNode != nullptr && currentNode->data != target)
    {
        currentNode = currentNode->next;
    }

    if (currentNode == nullptr)
    {
        throw runtime_error("Target not found");
    }
    else if (currentNode->next == nullptr)
    {
        throw runtime_error("No element after");
    }
    else
    {
        FNode *deleteNode = currentNode->next;
        currentNode->next = deleteNode->next;
        out = deleteNode->data;
        delete deleteNode;
    }
    --size;
    return true;
}

bool LinkedList::delValue(const string &target, string &out)
{
    FNode *currentNode = head;
    FNode *beforeCurrentNode = nullptr;

    while (currentNode != nullptr && currentNode->data != target)
    {
        beforeCurrentNode = currentNode;
        currentNode = currentNode->next;
    }

    if (currentNode == nullptr)
    {
        throw runtime_error("Target not found");
    }
    else
    {
        if (beforeCurrentNode == nullptr)
        {
            head = head->next;
        }
        else if (currentNode->next == nullptr)
        {
            beforeCurrentNode->next = nullptr;
        }
        else
        {
            beforeCurrentNode->next = currentNode->next;
        }
        out = currentNode->data;
        delete currentNode;
    }
    --size;
    return true;
}

bool LinkedList::search(const string &value) const
{
    FNode *currentNode = head;

    while (currentNode != nullptr && currentNode->data != value)
    {
        currentNode = currentNode->next;
    }

    if (currentNode == nullptr)
    {
        return false;
    }
    else
    {
        return true;
    }
}

bool LinkedList::getHead(string &out) const
{
    if (head == nullptr)
        return false;
    out = head->data;
    return true;
}

bool LinkedList::getTail(string &out) const
{
    if (head == nullptr)
        return false;
    FNode *currentNode = head;
    while (currentNode->next != nullptr)
        currentNode = currentNode->next;
    out = currentNode->data;
    return true;
}

void LinkedList::print() const
{
    FNode *currentNode = head;
    while (currentNode != nullptr)
    {
        cout << currentNode->data << " ";
        currentNode = currentNode->next;
    }
    cout << "\n";
}

void LinkedList::saveToBinary(const string &filename) const
{
    ofstream file(filename, ios::binary);
    if (!file.is_open())
        throw runtime_error("Failed to open file");
    file.write(reinterpret_cast<const char *>(&size), sizeof(size));
    FNode *cur = head;
    while (cur != nullptr)
    {
        size_t len = cur->data.length();
        file.write(reinterpret_cast<const char *>(&len), sizeof(len));
        file.write(cur->data.c_str(), len);
        cur = cur->next;
    }
    file.close();
}

void LinkedList::loadFromBinary(const string &filename)
{
    ifstream file(filename, ios::binary);
    if (!file.is_open())
        throw runtime_error("Failed to open file");
    while (head != nullptr)
    {
        FNode *temp = head;
        head = head->next;
        delete temp;
    }
    head = nullptr;
    size = 0;

    size_t new_size = 0;
    if (!file.read(reinterpret_cast<char *>(&new_size), sizeof(new_size)))
        return;

    for (size_t i = 0; i < new_size; i++)
    {
        size_t len;
        file.read(reinterpret_cast<char *>(&len), sizeof(len));
        string s(len, '\0');
        file.read(&s[0], len);
        pushTail(s);
    }
    file.close();
}

void LinkedList::saveToFile(const string &filename) const
{
    ofstream file(filename);
    if (!file.is_open())
    {
        throw runtime_error("Failed to open file");
    }
    else
    {
        FNode *currentNode = head;
        while (currentNode != nullptr)
        {
            file << currentNode->data << " ";
            currentNode = currentNode->next;
        }
    }
}

void LinkedList::loadFromFile(const string &filename)
{
    ifstream file(filename);
    if (!file.is_open())
    {
        throw runtime_error("Failed to open file");
    }

    string line;
    if (getline(file, line))
    {
        stringstream ss(line);
        string currentData;

        while (ss >> currentData)
            pushTail(currentData);
    }
}

bool LinkedList::isEmpty() const { return head == nullptr; }

size_t LinkedList::getSize() const { return size; }