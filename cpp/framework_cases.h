#pragma once
// Identical scenarios, independently executed by each framework.
#include "Array.h"
#include "ForwardList.h"
#include "List.h"
#include "Queue.h"
#include "Stack.h"
#include "FullBinaryTree.h"
#include "HashSet.h"
#include "OpenTable.h"
inline void case_array(){ArrayADT a;for(int i=0;i<100;++i)a.push("x");a.insert(0,"a");a.set(1,"b");LAB_EQUAL(a.get(1),"b");a.remove(0);ArrayADT b(a),c;c=b;LAB_EQUAL(c.size(),100);LAB_EQUAL(c.values()[0],"b");
    LAB_THROW(a.get(999),std::exception);
    LAB_THROW(a.set(999,""),std::exception);
    LAB_THROW(a.remove(999),std::exception);
    LAB_THROW(a.insert(999,""),std::exception);}
template<class L> void listTest(){L l;
    LAB_THROW(l.removeFront(),std::exception);
    LAB_THROW(l.removeBack(),std::exception);
    LAB_THROW(l.removeValue("x"),std::exception);
    LAB_THROW(l.removeBefore("x"),std::exception);
    LAB_THROW(l.removeAfter("x"),std::exception);
    LAB_THROW(l.insertBefore("x","y"),std::exception);
    LAB_THROW(l.insertAfter("x","y"),std::exception);l.pushBack("b");l.pushFront("a");l.pushBack("d");l.insertBefore("d","c");l.insertAfter("d","e");l.insertBefore("a","z");LAB_EQUAL(l.get(2),"b");LAB_CHECK(l.contains("c"));LAB_CHECK(!l.contains("x"));LAB_EQUAL(l.values().size(),6);l.removeBefore("d");l.removeAfter("b");l.removeValue("b");l.removeBack();l.removeFront();l.removeBack();LAB_EQUAL(l.size(),0);
    LAB_THROW(l.get(0),std::exception);}
inline void case_lists(){listTest<SinglyList>();listTest<DoublyList>();}
template<class T> void linear(){T a;
    LAB_THROW(a.pop(),std::exception);
    LAB_THROW(a.get(),std::exception);for(int i=0;i<100;++i)a.push("x");T b(a),c;c=b;LAB_EQUAL(c.get(),"x");LAB_EQUAL(c.values().size(),100);for(int i=0;i<100;++i)LAB_EQUAL(c.pop(),"x");}
inline void case_stack_queue(){linear<StackADT>();linear<QueueADT>();}
inline void case_tree(){FullBinaryTree t;LAB_CHECK(t.isFull());LAB_CHECK(t.values().empty());for(int i=0;i<15;++i){t.insert(std::to_string(i));LAB_EQUAL(t.isFull(),i%2==0);}LAB_CHECK(t.contains("14"));LAB_CHECK(!t.contains("z"));LAB_CHECK(t.values()==t.insertionValues());}
inline void case_hash(){HashSet s;for(bool mode:{false,true}){OpenTable<int> t(mode);for(int i=0;i<100;++i){auto k=std::to_string(i);t.put(k,i);t.put(k,i+1);LAB_EQUAL(*t.find(k),i+1);s.add(k);}LAB_EQUAL(t.size(),100);LAB_CHECK(t.capacity()>=100);LAB_CHECK(t.loadFactor()>0);for(int i=0;i<100;++i){auto k=std::to_string(i);LAB_CHECK(t.contains(k));LAB_CHECK(t.erase(k));LAB_CHECK(!t.erase(k));}LAB_CHECK(!t.find("missing"));}LAB_EQUAL(s.size(),100);LAB_EQUAL(s.values().size(),100);LAB_CHECK(!s.add("0"));LAB_CHECK(s.has("0"));LAB_CHECK(s.remove("0"));LAB_CHECK(!s.remove("0"));}
#include "Serialization.h"
#include <sstream>
inline void case_serialization(){
    std::vector<std::string> v={"", "hello world", "строка", std::string("a\0b",3)};
    std::stringstream s;saveBinary(s,v);LAB_CHECK(loadBinary(s)==v);
    std::stringstream empty;
    LAB_THROW(loadBinary(empty),std::runtime_error);
    std::stringstream shortData(s.str().substr(0,s.str().size()-1));
    LAB_THROW(loadBinary(shortData),std::runtime_error);
    std::stringstream huge;
    LAB_THROW(saveBinary(huge,{std::string(1000001,'x')}),std::runtime_error);
    std::stringstream bad(std::string(4,'\xff'));
    LAB_THROW(loadBinary(bad),std::runtime_error);
    std::stringstream fail;fail.setstate(std::ios::badbit);
    LAB_THROW(saveBinary(fail,{}),std::runtime_error);
    std::stringstream treeFile;FullBinaryTree a,b;a.insert("a");a.insert("b");a.insert("c");saveBinary(treeFile,a.insertionValues());for(auto& x:loadBinary(treeFile))b.insert(x);LAB_CHECK(b.isFull());LAB_CHECK(a.values()==b.values());
}

#include "ObjectIO.h"
template<class T> void roundtrip(T& a,T& b){std::stringstream s;saveObject(s,a);loadObject(s,b);std::stringstream x,y;saveObject(x,a);saveObject(y,b);LAB_CHECK(x.str()==y.str());}
inline void case_objects(){
 ArrayADT a,b;a.push("a");a.push("b");roundtrip(a,b);
 SinglyList c,d;c.pushBack("a");c.pushBack("b");roundtrip(c,d);
 DoublyList e,f;e.pushBack("a");e.pushBack("b");roundtrip(e,f);
 QueueADT g,h;g.push("a");g.push("b");roundtrip(g,h);
 StackADT i,j;i.push("a");i.push("b");roundtrip(i,j);
 FullBinaryTree k,l;k.insert("a");k.insert("b");k.insert("c");roundtrip(k,l);
 HashSet m,n;m.add("a");roundtrip(m,n);
 for(bool mode:{false,true}){OpenTable<std::string> o(mode),p(mode);o.put("a","b");roundtrip(o,p);LAB_EQUAL(*p.find("a"),"b");std::stringstream bad;saveBinary(bad,{"a"});
    LAB_THROW(loadObject(bad,p),std::runtime_error);}
}
inline void case_empty_objects(){
 ArrayADT a,b;roundtrip(a,b);a=a;
 QueueADT q,r;roundtrip(q,r);q=q;
 StackADT s,t;roundtrip(s,t);s=s;
 SinglyList l,m;roundtrip(l,m);
 DoublyList d,e;roundtrip(d,e);
 FullBinaryTree f,g;roundtrip(f,g);
 HashSet h,i;roundtrip(h,i);
 OpenTable<std::string> j(false),k(false);roundtrip(j,k);
}

// Exercise full tables, tombstone reuse and rebuild without growth.
inline void case_hash_boundaries(bool mode) {
    {
        OpenTable<int> t(mode, 8, 1.0);
        for (int i=0; i<8; ++i) t.put(std::to_string(i), i);
        LAB_EQUAL(t.size(), 8u);
        LAB_CHECK(!t.contains("missing"));
        LAB_CHECK(t.erase("0"));
        t.put("replacement", 42);
        LAB_CHECK(t.contains("replacement"));
        LAB_EQUAL(t.size(), 8u);
        t.put("overflow", 43);
        LAB_CHECK(t.capacity() > 8u);
        LAB_CHECK(t.contains("overflow"));
        OpenTable<int> u(mode, 8, 0.7);
        for (int i=0; i<5; ++i) u.put(std::to_string(i), i);
        for (int i=0; i<5; ++i) LAB_CHECK(u.erase(std::to_string(i)));
        for (int i=5; i<10; ++i) u.put(std::to_string(i), i);
        LAB_EQUAL(u.size(), 5u);
        LAB_CHECK(u.resizes > 0);
    }
}

// Exercise both value types, including collisions, growth and tombstones.
inline void case_string_table_boundaries(bool mode) {
    {
        OpenTable<std::string> t(mode, 8, 1.0);
        for (int i=0; i<8; ++i) t.put(std::to_string(i), "value");
        t.put("0", "updated");
        LAB_EQUAL(*t.find("0"), "updated");
        LAB_CHECK(!t.contains("missing"));
        LAB_CHECK(t.erase("0"));
        t.put("replacement", "new");
        t.put("overflow", "extra");
        LAB_EQUAL(t.size(), 9u);
        LAB_CHECK(t.capacity()>8u);
        LAB_CHECK(t.loadFactor()>0);
        LAB_EQUAL(t.entries().size(), 9u);
        OpenTable<std::string> u(mode, 8, 0.7);
        for (int i=0; i<5; ++i) u.put(std::to_string(i), "value");
        for (int i=0; i<5; ++i) LAB_CHECK(u.erase(std::to_string(i)));
        for (int i=5; i<10; ++i) u.put(std::to_string(i), "new");
        LAB_EQUAL(u.size(), 5u);
        LAB_CHECK(u.resizes>0);
    }
}

inline void case_mode(bool mode) {
    case_hash_boundaries(mode);
    case_string_table_boundaries(mode);
    OpenTable<int> t(mode, 17);
    for(int i=0;i<100;++i){auto k=std::to_string(i);t.put(k,i);t.put(k,i+1);LAB_EQUAL(*t.find(k),i+1);}
    LAB_EQUAL(t.entries().size(),100u);
    for(int i=0;i<100;++i){auto k=std::to_string(i);LAB_CHECK(t.contains(k));LAB_CHECK(t.erase(k));LAB_CHECK(!t.erase(k));}
    LAB_CHECK(!t.find("missing")); LAB_CHECK(t.loadFactor()==0); LAB_CHECK(t.capacity()>=100);
    OpenTable<std::string> a(mode),b(mode); a.put("a","b");roundtrip(a,b);LAB_EQUAL(*b.find("a"),"b");
    LAB_CHECK(!b.erase("missing"));
}

#include "FileIO.h"
#include <chrono>
#include <filesystem>

// Each run uses its own directory, removed after the scenario.
class TestDirectory {
public:
    std::filesystem::path path;
    TestDirectory() {
        auto stamp = std::chrono::steady_clock::now().time_since_epoch().count();
        path = std::filesystem::temp_directory_path() /
            ("lab3-file-test-" + std::to_string(stamp));
        if (!std::filesystem::create_directory(path))
            throw std::runtime_error("cannot create test directory");
    }
    ~TestDirectory() {
        std::error_code ec;
        std::filesystem::remove_all(path, ec);
    }
};

template<class T>
void fileRoundtrip(const std::filesystem::path& path, const T& source, T& restored)
{
    saveObjectFile(path, source);
    LAB_CHECK(std::filesystem::is_regular_file(path));
    LAB_CHECK(std::filesystem::file_size(path) >= 4);
    loadObjectFile(path, restored);
    std::stringstream expected, actual;
    saveObject(expected, source);
    saveObject(actual, restored);
    LAB_EQUAL(expected.str(), actual.str());

    LAB_THROW(saveObjectFile(path / "invalid", source), std::runtime_error);
    LAB_THROW(loadObjectFile(path / "invalid", restored), std::runtime_error);
}

inline void case_file_serialization()
{
    TestDirectory temp;
    const auto path = temp.path / "state.bin";
    const std::string unusual("a\0b", 3);
    const std::vector<std::string> values = {"", "hello world", "строка", unusual};

    ArrayADT a, a2;
    SinglyList s, s2;
    DoublyList d, d2;
    QueueADT q, q2;
    StackADT st, st2;
    FullBinaryTree tree, tree2;
    HashSet set, set2;

    for (const auto& value : values) {
        a.push(value);
        s.pushBack(value);
        d.pushBack(value);
        q.push(value);
        st.push(value);
        tree.insert(value);
        set.add(value);
    }
    fileRoundtrip(path, a, a2);
    fileRoundtrip(path, s, s2);
    fileRoundtrip(path, d, d2);
    fileRoundtrip(path, q, q2);
    fileRoundtrip(path, st, st2);
    fileRoundtrip(path, tree, tree2);
    fileRoundtrip(path, set, set2);
    LAB_CHECK(s2.values() == values);
    LAB_CHECK(d2.values() == values);
    LAB_EQUAL(q2.pop(), values.front());
    LAB_EQUAL(st2.pop(), values.back());
    LAB_CHECK(tree2.values() == tree.values());
    LAB_CHECK(set2.has(unusual));

    for (bool mode : {false, true}) {
        OpenTable<std::string> h(mode), h2(mode);
        h.put("key", "value");
        fileRoundtrip(path, h, h2);
        LAB_CHECK(h2.contains("key"));
        LAB_EQUAL(*h2.find("key"), "value");

        OpenTable<int> numbers(mode), numbers2(mode);
        numbers.put("count", -42);
        fileRoundtrip(path, numbers, numbers2);
        LAB_CHECK(numbers2.contains("count"));
        LAB_EQUAL(*numbers2.find("count"), -42);

        std::stringstream odd, invalid;
        saveBinary(odd, {"key"});
        LAB_THROW(loadObject(odd, numbers2), std::runtime_error);
        saveBinary(invalid, {"key", "12x"});
        LAB_THROW(loadObject(invalid, numbers2), std::runtime_error);
    }

    // Empty object and corrupted file.
    ArrayADT empty, empty2;
    fileRoundtrip(path, empty, empty2);
    LAB_EQUAL(empty2.size(), 0u);
    {
        std::ofstream out(path, std::ios::binary | std::ios::trunc);
        out.put('x');
    }
    ArrayADT invalid;
    LAB_THROW(loadObjectFile(path, invalid), std::runtime_error);
    LAB_EQUAL(invalid.size(), 0u);
}
