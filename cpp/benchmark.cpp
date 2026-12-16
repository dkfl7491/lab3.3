#include "Array.h"
#include "ForwardList.h"
#include "List.h"
#include "Queue.h"
#include "Stack.h"
#include "FullBinaryTree.h"
#include "HashSet.h"
#include "OpenTable.h"
#include <chrono>
#include <iostream>
template<class F> void bench(const char* name,F f){auto start=std::chrono::steady_clock::now();for(int i=0;i<10000;++i)f(i);auto end=std::chrono::steady_clock::now();std::cout<<name<<": "<<std::chrono::duration<double,std::nano>(end-start).count()/10000<<" ns/op\n";}
int main(){ArrayADT a;SinglyList s;DoublyList d;QueueADT q;StackADT st;FullBinaryTree t;HashSet h;OpenTable<int> l(false),r(true);
bench("Array push",[&](int i){a.push(std::to_string(i));});bench("Singly push",[&](int i){s.pushBack(std::to_string(i));});bench("Doubly push",[&](int i){d.pushBack(std::to_string(i));});bench("Queue push",[&](int i){q.push(std::to_string(i));});bench("Stack push",[&](int i){st.push(std::to_string(i));});bench("Tree insert",[&](int i){t.insert(std::to_string(i));});bench("HashSet add",[&](int i){h.add(std::to_string(i));});bench("Linear put",[&](int i){l.put(std::to_string(i),i);});bench("Double put",[&](int i){r.put(std::to_string(i),i);});}
