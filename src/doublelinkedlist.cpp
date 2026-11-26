#include "doublelinkedlist.h"
#include <iostream>
#include <fstream>
#include <sstream>
using namespace std;

DoubleLinkedList::DoubleLinkedList() : head(nullptr), tail(nullptr), size(0) {}

DoubleLinkedList::~DoubleLinkedList()
{
    while (head != nullptr)
    {
        LNode *temp = head;
        head = head->next;
        delete temp;
    }
}

void DoubleLinkedList::pushHead(const string &value)
{
    LNode *node = new LNode{value, nullptr, nullptr};
    node->next = head;
    if (head != nullptr)
    {
        head->prev = node;
    }
    else
    {
        tail = node;
    }
    head = node;
    ++size;
}

void DoubleLinkedList::pushTail(const string &value)
{
    LNode *node = new LNode{value, tail, nullptr};
    if (tail != nullptr)
    {
        tail->next = node;
    }
    else
    {
        head = node;
    }
    tail = node;
    ++size;
}

void DoubleLinkedList::pushBefore(const string &target, const string &value)
{
    LNode *cur = head;
    while (cur != nullptr && cur->data != target)
    {
        cur = cur->next;
    }
    if (cur == nullptr)
    {
        throw std::runtime_error("Target not found");
    }

    if (cur == head)
    {
        pushHead(value);
        return;
    }

    LNode *node = new LNode{value, cur->prev, cur};
    cur->prev->next = node;
    cur->prev = node;
    ++size;
}

void DoubleLinkedList::pushAfter(const string &target, const string &value)
{
    LNode *cur = head;
    while (cur != nullptr && cur->data != target)
    {
        cur = cur->next;
    }
    if (cur == nullptr)
    {
        throw std::runtime_error("Target not found");
    }
    if (cur == tail)
    {
        pushTail(value);
        return;
    }

    LNode *node = new LNode{value, cur, cur->next};
    cur->next->prev = node;
    cur->next = node;
    ++size;
}

bool DoubleLinkedList::delHead(string &out)
{
    if (head == nullptr)
        return false;
    LNode *old = head;
    out = old->data;
    head = old->next;
    if (head != nullptr)
    {
        head->prev = nullptr;
    }
    else
    {
        tail = nullptr;
    }
    delete old;
    --size;
    return true;
}

bool DoubleLinkedList::delTail(string &out)
{
    if (tail == nullptr)
        return false;
    LNode *old = tail;
    out = tail->data;
    tail = old->prev;
    if (tail != nullptr)
    {
        tail->next = nullptr;
    }
    else
    {
        head = nullptr;
    }
    delete old;
    --size;
    return true;
}

bool DoubleLinkedList::delBefore(const string &target, string &out)
{
    LNode *currentNode = head;

    while (currentNode != nullptr && currentNode->data != target)
    {
        currentNode = currentNode->next;
    }

    if (currentNode == nullptr)
    {
        throw std::runtime_error("Target not found");
    }
    else if (currentNode == head)
    {
        throw std::runtime_error("No element before");
    }
    else if (currentNode->prev == head)
    {
        LNode *deleteNode = head;

        head = head->next;
        head->prev = nullptr;
        out = deleteNode->data;
        --size;
        delete deleteNode;
    }
    else
    {
        LNode *deleteNode = currentNode->prev;

        deleteNode->prev->next = currentNode;
        currentNode->prev = deleteNode->prev;
        out = deleteNode->data;
        --size;
        delete deleteNode;
    }
    return true;
}

bool DoubleLinkedList::delAfter(const string &target, string &out)
{
    LNode *currentNode = head;

    while (currentNode != nullptr && currentNode->data != target)
    {
        currentNode = currentNode->next;
    }

    if (currentNode == nullptr)
    {
        throw std::runtime_error("Target not found");
    }
    else if (currentNode->next == nullptr)
    {
        throw std::runtime_error("No element after it");
    }
    else
    {
        LNode *deleteNode = currentNode->next;

        currentNode->next = deleteNode->next;
        if (deleteNode->next != nullptr)
            deleteNode->next->prev = currentNode;
        else
            tail = currentNode;

        out = deleteNode->data;
        --size;
        delete deleteNode;
    }
    return true;
}

bool DoubleLinkedList::delValue(const string &target, string &out)
{
    LNode *cur = head;
    while (cur != nullptr && cur->data != target)
    {
        cur = cur->next;
    }
    if (cur == nullptr)
        throw std::runtime_error("Target not found");

    if (cur->prev != nullptr)
    {
        cur->prev->next = cur->next;
    }
    else
    {
        head = cur->next;
    }
    if (cur->next != nullptr)
    {
        cur->next->prev = cur->prev;
    }
    else
    {
        tail = cur->prev;
    }
    out = cur->data;
    delete cur;
    --size;
    return true;
}

size_t DoubleLinkedList::getSize() const { return size; }

bool DoubleLinkedList::search(const string &value) const
{
    LNode *cur = head;
    while (cur != nullptr)
    {
        if (cur->data == value)
            return true;
        cur = cur->next;
    }
    return false;
}

bool DoubleLinkedList::getHead(string &out) const
{
    if (head == nullptr)
        return false;
    out = head->data;
    return true;
}

bool DoubleLinkedList::getTail(string &out) const
{
    if (tail == nullptr)
        return false;
    out = tail->data;
    return true;
}

bool DoubleLinkedList::isEmpty() const { return head == nullptr; }

void DoubleLinkedList::print() const
{
    LNode *cur = head;
    while (cur != nullptr)
    {
        cout << cur->data << " ";
        cur = cur->next;
    }
    cout << endl;
}

void DoubleLinkedList::saveToBinary(const string &filename) const
{
    ofstream file(filename, ios::binary);
    if (!file.is_open()) 
        throw std::runtime_error("Failed to open file");

    file.write(reinterpret_cast<const char*>(&size), sizeof(size));

    LNode* cur = head;
    while (cur != nullptr) {
        size_t len = cur->data.length();
        file.write(reinterpret_cast<const char*>(&len), sizeof(len));
        file.write(cur->data.c_str(), len);
        cur = cur->next;
    }
    file.close();
}


void DoubleLinkedList::loadFromBinary(const string &filename)
{
    ifstream file(filename, ios::binary);
    if (!file.is_open()) 
        throw std::runtime_error("Failed to open file");

    while (head != nullptr) {
        LNode* temp = head;
        head = head->next;
        delete temp;
    }
    head = nullptr;
    tail = nullptr;
    size = 0;

    size_t new_size = 0;
    if (!file.read(reinterpret_cast<char*>(&new_size), sizeof(new_size))) {
        file.close();
        return;
    }

    for (size_t i = 0; i < new_size; i++) {
        size_t len;
        file.read(reinterpret_cast<char*>(&len), sizeof(len));
        string s(len, '\0');
        file.read(&s[0], len);
        pushTail(s);
    }
    file.close();
}

void DoubleLinkedList::saveToFile(const string &filename) const
{
    ofstream file(filename);
    if (!file.is_open())
    {
        throw runtime_error("Failed to open file");
    }
    else
    {
        LNode *currentNode = head;
        while (currentNode != nullptr)
        {
            file << currentNode->data << " ";
            currentNode = currentNode->next;
        }
    }
}

void DoubleLinkedList::loadFromFile(const string &filename)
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