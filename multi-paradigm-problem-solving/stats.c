/*
 * stats.c - Mean, median and mode of a list of integers (procedural C).
 *
 * Build:  gcc -Wall -Wextra -std=c11 -o stats stats.c -lm
 * Usage:  ./stats 4 1 2 2 3 3 9      (or run with no arguments for demo data)
 */
#include <errno.h>
#include <limits.h>
#include <math.h>
#include <stdio.h>
#include <stdlib.h>

/* Sort in place (insertion sort, written by hand per the assignment). */
static void sort_ints(int *a, size_t n) {
    for (size_t i = 1; i < n; i++) {
        int key = a[i];
        size_t j = i;
        while (j > 0 && a[j - 1] > key) {
            a[j] = a[j - 1];
            j--;
        }
        a[j] = key;
    }
}

/* Mean: uses long long for the sum to reduce overflow risk. */
static double calc_mean(const int *a, size_t n) {
    long long sum = 0;
    for (size_t i = 0; i < n; i++) sum += a[i];
    return (double)sum / (double)n;
}

/* Median: requires a SORTED array. */
static double calc_median(const int *sorted, size_t n) {
    if (n % 2 == 1) return (double)sorted[n / 2];
    return ((double)sorted[n / 2 - 1] + (double)sorted[n / 2]) / 2.0;
}

/*
 * Mode: requires a SORTED array. Returns a malloc'd array of every value that
 * ties for the highest frequency; *mode_count receives its length and
 * *freq receives the frequency. Caller must free() the result. NULL on failure.
 */
static int *calc_mode(const int *sorted, size_t n, size_t *mode_count, size_t *freq) {
    size_t best = 0, count = 0;

    /* Pass 1: find the longest run of equal values. */
    for (size_t i = 0; i < n; i++) {
        count = (i > 0 && sorted[i] == sorted[i - 1]) ? count + 1 : 1;
        if (count > best) best = count;
    }

    /* Pass 2: collect every value whose run length equals the best. */
    int *modes = malloc(n * sizeof *modes); /* worst case: all values distinct */
    if (modes == NULL) return NULL;

    size_t m = 0;
    count = 0;
    for (size_t i = 0; i < n; i++) {
        count = (i > 0 && sorted[i] == sorted[i - 1]) ? count + 1 : 1;
        if (count == best) modes[m++] = sorted[i];
    }

    *mode_count = m;
    *freq = best;
    return modes;
}

/* Extra: population standard deviation. */
static double calc_std_dev(const int *a, size_t n, double mean) {
    double acc = 0.0;
    for (size_t i = 0; i < n; i++) {
        double d = a[i] - mean;
        acc += d * d;
    }
    return sqrt(acc / (double)n);
}

static void print_array(const char *label, const int *a, size_t n) {
    printf("%s[", label);
    for (size_t i = 0; i < n; i++) printf(i ? ", %d" : "%d", a[i]);
    printf("]\n");
}

/* Parse a string as an int; returns 0 on success, -1 on failure. */
static int parse_int(const char *s, int *out) {
    char *end;
    errno = 0;
    long v = strtol(s, &end, 10);
    if (end == s || *end != '\0' || errno == ERANGE || v < INT_MIN || v > INT_MAX)
        return -1;
    *out = (int)v;
    return 0;
}

int main(int argc, char *argv[]) {
    static const int demo[] = {4, 1, 2, 2, 3, 3, 9};
    size_t n;
    int *data;

    if (argc == 1) {
        n = sizeof demo / sizeof demo[0];
        data = malloc(n * sizeof *data);
        if (data == NULL) { fputs("Out of memory\n", stderr); return 1; }
        for (size_t i = 0; i < n; i++) data[i] = demo[i];
        puts("(no arguments given - using demo data)");
    } else {
        n = (size_t)(argc - 1);
        data = malloc(n * sizeof *data);
        if (data == NULL) { fputs("Out of memory\n", stderr); return 1; }
        for (size_t i = 0; i < n; i++) {
            if (parse_int(argv[i + 1], &data[i]) != 0) {
                fprintf(stderr, "Error: '%s' is not a valid integer\n", argv[i + 1]);
                free(data);
                return 1;
            }
        }
    }

    print_array("Input:   ", data, n);
    sort_ints(data, n);
    print_array("Sorted:  ", data, n);

    double mean = calc_mean(data, n);
    double median = calc_median(data, n);
    size_t mode_count = 0, freq = 0;
    int *modes = calc_mode(data, n, &mode_count, &freq);
    if (modes == NULL) {
        fputs("Out of memory\n", stderr);
        free(data);
        return 1;
    }

    printf("Mean:    %.2f\n", mean);
    printf("Median:  %.2f\n", median);
    if (freq == 1)
        puts("Mode:    none (every value occurs once)");
    else {
        printf("Mode:    [");
        for (size_t i = 0; i < mode_count; i++) printf(i ? ", %d" : "%d", modes[i]);
        printf("] (each appears %zu times)\n", freq);
    }
    printf("Std dev: %.2f\n", calc_std_dev(data, n, mean));
    printf("Range:   %d to %d\n", data[0], data[n - 1]);

    free(modes);
    free(data);
    return 0;
}