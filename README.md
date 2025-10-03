# needle_haystack

Binary patching tool

Usage:
    
    # Replace one or more occurences of the needle (CCCE18BB421013AABC) in the input file:
    ./needlehaystack replaceall test_in.bin CCCE18BB421013AABC ABCD1337BEEFD00D42 test_out.bin
    
    # Replace a needle which is expected to exist exactly once (errors in case of multiple occurences):
    ./needlehaystack replaceonce test_in.bin CCCE18BB421013AABC ABCD1337BEEFD00D42 test_out.bin
