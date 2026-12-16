#pragma once
#include "Serialization.h"
#include "Array.h"
#include "ForwardList.h"
#include "List.h"
#include "Queue.h"
#include "Stack.h"
#include "FullBinaryTree.h"
#include "HashSet.h"
#include "OpenTable.h"
#include <algorithm>
#include <stdexcept>
// Restore into a newly constructed, empty object.
inline void saveObject(std::ostream& out, const ArrayADT& a) { saveBinary(out, {a.values(), a.values()+a.size()}); }
inline void loadObject(std::istream& in, ArrayADT& a) { auto v=loadBinary(in); for(auto& x:v) a.push(x); }
inline void saveObject(std::ostream& out, const SinglyList& a) { saveBinary(out,a.values()); }
inline void loadObject(std::istream& in, SinglyList& a) { auto v=loadBinary(in); for(auto& x:v) a.pushBack(x); }
inline void saveObject(std::ostream& out, const DoublyList& a) { saveBinary(out,a.values()); }
inline void loadObject(std::istream& in, DoublyList& a) { auto v=loadBinary(in); for(auto& x:v) a.pushBack(x); }
inline void saveObject(std::ostream& out, const QueueADT& a) { saveBinary(out,a.values()); }
inline void loadObject(std::istream& in, QueueADT& a) { auto v=loadBinary(in); for(auto& x:v) a.push(x); }
inline void saveObject(std::ostream& out, const StackADT& a) { saveBinary(out,a.values()); }
inline void loadObject(std::istream& in, StackADT& a) { auto v=loadBinary(in); for(auto i=v.rbegin();i!=v.rend();++i) a.push(*i); }
inline void saveObject(std::ostream& out, const FullBinaryTree& a) { saveBinary(out,a.insertionValues()); }
inline void loadObject(std::istream& in, FullBinaryTree& a) { auto v=loadBinary(in); for(auto& x:v) a.insert(x); }
inline void saveObject(std::ostream& out, const HashSet& a) { saveBinary(out,a.values()); }
inline void loadObject(std::istream& in, HashSet& a) { auto v=loadBinary(in); for(auto& x:v) a.add(x); }
inline void saveObject(std::ostream& out,const OpenTable<std::string>& a) {
    std::vector<std::string> v; for(auto& e:a.entries()){v.push_back(e.first);v.push_back(e.second);} saveBinary(out,v);
}
inline void loadObject(std::istream& in,OpenTable<std::string>& a) {
    auto v=loadBinary(in); if(v.size()%2) throw std::runtime_error("invalid pairs");
    for(std::size_t i=0;i<v.size();i+=2) a.put(v[i],v[i+1]);
}
