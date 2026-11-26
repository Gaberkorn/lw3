#ifndef DOUBLELINKEDLIST_H
#define DOUBLELINKEDLIST_H

#include <string>

class DoubleLinkedList
{
private:
    struct LNode{
        std::string data;
        LNode* prev;
        LNode* next;
        explicit LNode(const std::string& val, LNode* p, LNode* n) : data(val), prev(p), next(n) {}
    };
    LNode* head;
    LNode* tail;
    size_t size;
public:
    DoubleLinkedList();
    ~DoubleLinkedList();

    void pushHead(const std::string& value);
    void pushTail(const std::string& value);
    void pushBefore(const std::string& target, const std::string& value);
    void pushAfter(const std::string& target, const std::string& value);

    bool delHead(std::string& out);
    bool delTail(std::string& out);
    bool delBefore(const std::string& target, std::string& out);
    bool delAfter(const std::string& target, std::string& out);
    bool delValue(const std::string &target, std::string &out);

    size_t getSize() const;
    bool search(const std::string& value) const;
    bool getHead(std::string& out) const;
    bool getTail(std::string& out) const;

    bool isEmpty() const;
    void print() const;

    void saveToBinary(const std::string& filename) const;
    void loadFromBinary(const std::string& filename);
    void saveToFile(const std::string& filename) const;
    void loadFromFile(const std::string& filename);
};
#endif