class Solution {
public:
    vector<int> getConcatenation(vector<int>& nums) {
        size_t n=2*nums.size();
        vector<int> ans;
        ans.reserve(n);
        for (int j=0;j<2;++j){
            for (int i:nums){
                ans.push_back(i);
        };
        };
        return ans;
        
    }
};