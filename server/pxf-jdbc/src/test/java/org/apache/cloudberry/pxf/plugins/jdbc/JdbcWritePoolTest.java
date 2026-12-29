package org.apache.cloudberry.pxf.plugins.jdbc;

/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file
 * distributed with this work for additional information
 * regarding copyright ownership.  The ASF licenses this file
 * to you under the Apache License, Version 2.0 (the
 * "License"); you may not use this file except in compliance
 * with the License.  You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.Timeout;

import java.io.IOException;
import java.sql.SQLException;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.TimeoutException;

import static org.junit.jupiter.api.Assertions.assertInstanceOf;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

@Timeout(10)
class JdbcWritePoolTest {

    @Test
    void waitsForAnyWorkerWhenFull() throws Exception {
        CountDownLatch first = new CountDownLatch(1);
        CountDownLatch second = new CountDownLatch(1);
        CountDownLatch third = new CountDownLatch(1);
        try (JdbcWritePool pool = new JdbcWritePool(2)) {
            pool.submit(() -> {
                first.await();
                return null;
            });
            pool.submit(() -> {
                second.await();
                return null;
            });

            FutureTask<Void> producer = submitInBackground(pool, third);
            assertThrows(TimeoutException.class, () -> producer.get(100, TimeUnit.MILLISECONDS));

            // The first task is still blocked. The second result must free a slot.
            second.countDown();
            producer.get(5, TimeUnit.SECONDS);
            assertTrue(third.await(5, TimeUnit.SECONDS));
            first.countDown();
            pool.finish();
        }
    }

    @Test
    void failedWriteStopsSubmissionAtCapacity() throws Exception {
        SQLException failure = new SQLException("batch failed");
        try (JdbcWritePool pool = new JdbcWritePool(1)) {
            pool.submit(() -> failure);
            assertSame(failure, assertThrows(SQLException.class, () -> pool.submit(() -> null)));
        }
    }

    @Test
    void propagatesWorkerExceptionWhileDraining() throws Exception {
        IOException failure = new IOException("failed to bind row");
        try (JdbcWritePool pool = new JdbcWritePool(2)) {
            pool.submit(() -> {
                throw failure;
            });
            assertSame(failure, assertThrows(IOException.class, pool::finish));
        }
    }

    @Test
    void cancellationUnblocksProducer() throws Exception {
        CompletableFuture<Void> release = new CompletableFuture<>();
        JdbcWritePool pool = new JdbcWritePool(1);
        try {
            pool.submit(() -> {
                // Simulate a driver that ignores interruption until the server responds.
                release.join();
                return null;
            });
            FutureTask<Void> producer = submitInBackground(pool, new CountDownLatch(1));
            assertThrows(TimeoutException.class, () -> producer.get(100, TimeUnit.MILLISECONDS));
            pool.close();
            ExecutionException error = assertThrows(ExecutionException.class,
                    () -> producer.get(5, TimeUnit.SECONDS));
            assertInstanceOf(SQLException.class, error.getCause());
        } finally {
            release.complete(null);
            pool.close();
        }
    }

    private FutureTask<Void> submitInBackground(JdbcWritePool pool, CountDownLatch started)
            throws InterruptedException {
        CountDownLatch submitting = new CountDownLatch(1);
        FutureTask<Void> producer = new FutureTask<>(() -> {
            submitting.countDown();
            pool.submit(() -> {
                started.countDown();
                return null;
            });
            return null;
        });
        new Thread(producer).start();
        assertTrue(submitting.await(5, TimeUnit.SECONDS));
        return producer;
    }
}
