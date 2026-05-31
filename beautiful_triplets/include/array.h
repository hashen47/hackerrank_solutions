#ifndef ARRAY_H
#define ARRAY_H


/**

################################
# Dynamic Array Implementation #
################################


Table Of Content 
    How to use
        simple example that show how to use

    Functions
        all the api functions that user can use 

    Architecture
        notes about implementation of the library 


How to use 
    ```c
    #include <stdio.h>
    #include "array.h"                                      // this should be include to use array functions
    
    int main() {
        int *arr = NULL;                                    // create array pointer to store int data
        array_init(&arr);                                   // initialize the array
        
        for (int i = 0; i < 20; i++)
        array_append(&arr, i);                              // append data to array  
        
        printf("array size: %d\n", array_size(&arr));       // get the array size
        
        printf("first element: %d\n", array_get(&arr, 0));  // get the first element of the array
        
        array_free(&arr);                                   // free the array you done with it
    }
    ```


Functions
    T is the type of the array
    T** mean pointer to pointer in given type

    Example
        int *arr = NULL;

        T   is `int`
        T*  is `int*`
        T** is `int**`

    void array_init(T** arr_ptr_ptr)
        initialize the array

    void array_free(T** arr_ptr_ptr)
        free the array after used

    int array_size(T** arr_ptr_ptr)
        get the array length

    int array_cap(T** arr_ptr_ptr)
        get the array current capacity

    void array_append(T** arr_ptr_ptr, T val)
        append data to the end of the array

    T array_get(T** arr_ptr_ptr, int index)
        get data in given index

    T array_pop(T** arr_ptr_ptr)
        pop the last value from the array

    void array_set(T** arr_ptr_ptr, int index, T value)
        set value to given index

    void array_map(T** arr_ptr_ptr, T (*func_ptr)(int index, T value))
        change array values according to given map function

    void array_init_from(T** arr_ptr_ptr, T* static_arr_ptr, int len)
        create a array from static array


Architecture 

    Array storage structure

                MetaData
    |-------------------------------|------------------->
            int             int              any 
    |---------------|---------------|------------------->
        array len       array cap         array buf

    array len:
        element count currently array stored 
        data type is `int`

    array buf:
        array buf which stored the real data 
        data type depend on the type that user given 

    array cap:
        max element count currently array can store
        data type is `int`

    in allocated memory for array
        first 8 bytes (2 ints) dedicated to store array length and array capacity
        after that all buffer use to store array data 
*/


#include <stdio.h>
#include <stdlib.h>


#define ARRAY_METADATA_SIZE sizeof(int) * 2
#define ARRAY_INIT_BUF_SIZE 4


#define _array_len_ptr(arr_ptr_ptr) (int*)(*(arr_ptr_ptr))
#define _array_cap_ptr(arr_ptr_ptr) ((int*)(*(arr_ptr_ptr))) + 1
#define _array_buf_ptr(arr_ptr_ptr) ((int*)(*(arr_ptr_ptr))) + 2


#define array_len(arr_ptr_ptr) *(_array_len_ptr(arr_ptr_ptr))
#define array_cap(arr_ptr_ptr) *(_array_cap_ptr(arr_ptr_ptr))
#define array_init(arr_ptr_ptr)                                                                     \
do {                                                                                                \
    *(arr_ptr_ptr) = malloc((ARRAY_METADATA_SIZE) + sizeof(**(arr_ptr_ptr)) * ARRAY_INIT_BUF_SIZE); \
    if (*(arr_ptr_ptr) == NULL) break;                                                              \
    *(_array_len_ptr(arr_ptr_ptr)) = 0;                                                             \
    *(_array_cap_ptr(arr_ptr_ptr)) = ARRAY_INIT_BUF_SIZE;                                           \
} while(0)
#define array_free(arr_ptr_ptr)        \
do {                                   \
    if (*(arr_ptr_ptr) == NULL) break; \
    free(*(arr_ptr_ptr));              \
    *(arr_ptr_ptr) = NULL;             \
} while(0)
#define array_append(arr_ptr_ptr, val)                                                                                     \
do {                                                                                                                       \
    if (array_len(arr_ptr_ptr) + 1 >= array_cap(arr_ptr_ptr)) {                                                            \
        *(_array_cap_ptr(arr_ptr_ptr)) *= 2;                                                                               \
        void *new_ptr = realloc(*(arr_ptr_ptr), (ARRAY_METADATA_SIZE) + sizeof(**(arr_ptr_ptr)) * array_cap(arr_ptr_ptr)); \
        if (new_ptr == NULL) break;                                                                                        \
        *(arr_ptr_ptr) = new_ptr;                                                                                          \
    }                                                                                                                      \
    *((__typeof__(**(arr_ptr_ptr))*)(_array_buf_ptr(arr_ptr_ptr)) + (array_len(arr_ptr_ptr))++) = val;                     \
} while(0)
#define array_get(arr_ptr_ptr, index) *((__typeof__(**(arr_ptr_ptr))*)(_array_buf_ptr(arr_ptr_ptr)) + index)
#define array_pop(arr_ptr_ptr) *((__typeof__(**(arr_ptr_ptr))*)(_array_buf_ptr(arr_ptr_ptr)) + --(array_len(arr_ptr_ptr)))
#define array_set(arr_ptr_ptr, index, value) *((__typeof__(**(arr_ptr_ptr))*)(_array_buf_ptr(arr_ptr_ptr)) + index) = value
#define array_map(arr_ptr_ptr, func_ptr)                                     \
do {                                                                         \
    for (int i = 0; i < array_len(arr_ptr_ptr); i++)                         \
        array_set(arr_ptr_ptr, i, (func_ptr(i, array_get(arr_ptr_ptr, i)))); \
} while(0)
#define array_init_from(arr_ptr_ptr, static_arr_ptr, len) \
do {                                                      \
    array_init(arr_ptr_ptr);                              \
    if (*(arr_ptr_ptr) == NULL) break;                    \
    for (int i = 0; i < len; i++)                         \
        array_append(arr_ptr_ptr, static_arr_ptr[i]);     \
} while(0);


#endif
