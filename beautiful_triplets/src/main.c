#include <stdio.h>
#include <stdlib.h>
#include <stdbool.h>
#include <string.h>
#include "../include/array.h"

#define FILEPATH "data.txt"

int *read_all_nums_from_file(void);

// solution
int beautiful_triplets(int **data);

int main() {
    int *data = read_all_nums_from_file();
    int count = beautiful_triplets(&data);
    printf("count: %d\n", count);
    array_free(&data);
}

int beautiful_triplets(int **arr) {
    int beautiful_triplet_count = 0;

    int array_count = array_get(arr, 0) + 2;
    int d = array_get(arr, 1);

    for (int i = 2; i < array_count; i++) {
        int n_i = array_get(arr, i);
        for (int j = i+1; j < array_count; j++) {
            int n_j = array_get(arr, j);
            if (n_j - n_i != d) continue;
            for (int k = j+1; k < array_count; k++) {
                int n_k = array_get(arr, k);
                if (n_k - n_j == d) {
                    beautiful_triplet_count++;
                    continue;
                }
            }
        }
    }

    return beautiful_triplet_count;
}

int *read_all_nums_from_file(void) {
    // open the file
    FILE *fp = fopen("data.txt", "r");

    // if any error opening file print it to stderr
    if (fp == NULL)
        perror("fopen fail");

    // init the array
    int *arr = NULL;
    array_init(&arr);

    char ch;
    int n = 0;
    while(true) {
        if ((ch = fgetc(fp)) == EOF)
            break;

        if (strncmp((const char*)&ch, "\n", 1) == 0) {
            array_append(&arr, n);
            n = 0;
            continue;
        }

        if (strncmp((const char*)&ch, " ", 1) == 0) {
            array_append(&arr, n);
            n = 0;
            continue;
        }

        n *= 10;
        n += ch-48;
    }

    fclose(fp);
    return arr;
}
