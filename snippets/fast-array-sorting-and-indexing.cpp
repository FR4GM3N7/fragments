#include <vector>
#include <algorithm>
#include <numeric>

std::pair<std::vector<int>, std::vector<int>> sortAndIndex(const std::vector<int>& arr) {
    std::vector<int> sortedArr = arr;
    std::vector<int> indexArr(arr.size());
    std::iota(indexArr.begin(), indexArr.end(), 0);
    std::sort(indexArr.begin(), indexArr.end(), [&](int a, int b) {
        return arr[a] < arr[b];
    });
    std::sort(sortedArr.begin(), sortedArr.end());
    return {sortedArr, indexArr};
}